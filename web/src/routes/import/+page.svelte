<script lang="ts">
  import { getContext } from 'svelte';
  import { ApiError, api } from '../../lib/api';
  import { bytes, num } from '../../lib/format';
  import type { Async } from '../../lib/async.svelte';
  import type { DetectItem, Issue, Meta, Report } from '../../lib/types';
  import Badge from '../../lib/components/Badge.svelte';
  import Button from '../../lib/components/Button.svelte';
  import Card from '../../lib/components/Card.svelte';
  import Empty from '../../lib/components/Empty.svelte';
  import ErrorBox from '../../lib/components/ErrorBox.svelte';
  import SectionTitle from '../../lib/components/SectionTitle.svelte';
  import Spinner from '../../lib/components/Spinner.svelte';

  const meta = getContext<Async<Meta>>('meta');

  type Step = 1 | 2 | 3 | 4 | 5 | 6;

  const STEPS: { n: Step; label: string }[] = [
    { n: 1, label: '上传' },
    { n: 2, label: '识别' },
    { n: 3, label: '预检' },
    { n: 4, label: '裁决' },
    { n: 5, label: '执行' },
    { n: 6, label: '结果' }
  ];

  let step = $state<Step>(1);
  let files = $state<File[]>([]);
  // null 表示「识别还没有结果」：可能正在上传，也可能识别请求失败了。
  // 这两种状态都必须给用户出路，所以不能和「识别出 0 个文件」混为一谈。
  let detected = $state<DetectItem[] | null>(null);
  let report = $state<Report | null>(null);
  let committed = $state<Report | null>(null);
  let busy = $state(false);
  // 上传 + 识别单独一个开关：它和「预检中」语义不同，
  // 共用一个 busy 会让第 2 步的按钮文案自相矛盾。
  let detecting = $state(false);
  let error = $state<string | null>(null);
  // 裁决：conflictKey -> 'old' | 'new'（原 ConflictStep 的本地 pick 与页面级 overrides 成对更新）
  let overrides = $state<Record<string, string>>({});
  let pick = $state<Record<string, 'old' | 'new'>>({});
  // 拖拽中（用于给虚线框加高亮）。整页可放，所以状态挂在页面级别。
  let dragging = $state(false);
  let inputEl = $state<HTMLInputElement | null>(null);
  // 写入过程中的中止器：导入大文件要一会儿，得给个出口。
  // $state.raw：AbortController 不该被代理成响应式对象。
  let abort = $state.raw<AbortController | null>(null);

  const blocking = $derived((detected ?? []).filter((d) => d.blocking));

  // 预检报告的问题清单（原 PreviewStep 的 errs/warns 与 IssueList 分组）
  const previewErrs = $derived((report?.issues ?? []).filter((i) => i.severity === 'error'));
  const previewWarns = $derived((report?.issues ?? []).filter((i) => i.severity === 'warn'));
  const issueGroups = $derived.by(() => {
    // 派生内每次求值新建的临时结构，用普通对象即可，不需要响应式集合。
    const m: Record<string, { code: string; severity: string; n: number; sample: Issue }> = {};
    for (const i of [...previewErrs, ...previewWarns].slice(0, 200)) {
      const cur = m[i.code];
      if (cur) cur.n += 1;
      else m[i.code] = { code: i.code, severity: i.severity, n: 1, sample: i };
    }
    return Object.values(m).sort((a, b) => b.n - a.n);
  });

  // 裁决页的冲突列表：在闭包里直接读 report 会丢掉 {#if} 的类型收窄，
  // 用派生值拿到非空数组。
  const conflicts = $derived(report?.conflicts ?? []);
  const conflictSides = ['old', 'new'] as const;

  // 拖放监听挂在 window 上而不是那只虚线框上。两个原因：
  // 1. 虚线框只有 100 多像素高，拖到卡片标题、说明文字或文件列表上就落到框外，
  //    浏览器会按默认行为直接打开/下载 CSV —— 页面看起来「拖了没反应」；
  // 2. 只有拦住默认行为，才能保证拖歪了也不会把当前页面顶掉。
  // 只在嵌套回调里读 step / detect：effect 本体不依赖它们，监听只挂一次。
  $effect(() => {
    const isFileDrag = (e: DragEvent) => Array.from(e.dataTransfer?.types ?? []).includes('Files');

    const onDragOver = (e: DragEvent) => {
      if (!isFileDrag(e)) return;
      e.preventDefault();
      if (e.dataTransfer) e.dataTransfer.dropEffect = 'copy';
      dragging = true;
    };
    const onDragLeave = (e: DragEvent) => {
      // relatedTarget 为 null 才是真的离开窗口；在子元素之间移动时不清高亮，免得闪。
      if (e.relatedTarget === null) dragging = false;
    };
    const onDrop = (e: DragEvent) => {
      if (!isFileDrag(e)) return;
      e.preventDefault();
      dragging = false;
      const list = pickCsvFiles(e.dataTransfer);
      if (!list.length) {
        error = '只认 CSV / TXT。Rond 导出的是四份 .csv 文件，文件夹和压缩包不行。';
        return;
      }
      if (step === 1) void detect(list);
      else error = '当前已经在导入流程里。要换文件，请先回到第 1 步点「重选文件」。';
    };

    window.addEventListener('dragover', onDragOver);
    window.addEventListener('dragleave', onDragLeave);
    window.addEventListener('drop', onDrop);
    return () => {
      window.removeEventListener('dragover', onDragOver);
      window.removeEventListener('dragleave', onDragLeave);
      window.removeEventListener('drop', onDrop);
    };
  });

  async function detect(list: File[]) {
    // 选完文件立刻进第 2 步。上传 + 识别 1~2 MB 也要一两秒，若停在第 1 步
    // 什么都不显示，用户只会以为「选完没反应」—— 这正是最容易被当成卡死的地方。
    files = list;
    detected = null;
    error = null;
    step = 2;
    detecting = true;
    try {
      const items = await api.detect(list);
      detected = items;
    } catch (e) {
      error = detectErrorText(e);
    } finally {
      detecting = false;
    }
  }

  async function onPreview() {
    error = null;
    busy = true;
    try {
      const rep = await api.preview(files);
      report = rep;
      // 默认沿用已导入的值，所以初始不写任何覆盖。
      overrides = {};
      pick = {};
      step = 3;
    } catch (e) {
      error = e instanceof Error ? e.message : String(e);
    } finally {
      busy = false;
    }
  }

  async function onCommit() {
    if (!report) return;
    error = null;
    busy = true;
    // 先切到「执行中」这一步再发请求：导入 1 万多行要一两秒，
    // 让用户盯着裁决页的按钮等，是最容易被当成卡死的地方。
    step = 5;
    const ac = new AbortController();
    abort = ac;
    try {
      const rep = await api.commit(
        report.batch_no,
        { weather_strategy: 'old', weather_overrides: overrides },
        ac.signal
      );
      committed = rep;
      step = 6;
      meta.reload();
    } catch (e) {
      if (e instanceof DOMException && e.name === 'AbortError') {
        // 用户自己取消的不算错误，回到裁决页让他决定下一步。
        step = 4;
        return;
      }
      error = e instanceof Error ? e.message : String(e);
      step = 4;
    } finally {
      abort = null;
      busy = false;
    }
  }

  async function onRollback() {
    if (!committed) return;
    error = null;
    busy = true;
    try {
      await api.rollback(committed.batch_no);
      committed = null;
      report = null;
      step = 1;
      meta.reload();
    } catch (e) {
      error = e instanceof Error ? e.message : String(e);
    } finally {
      busy = false;
    }
  }

  function resetTo(step1: Step) {
    // 「重选文件」：回到第 1 步并清掉识别结果
    if (step1 === 1) {
      detected = null;
      error = null;
    }
    step = step1;
  }

  function fmt(v: unknown): string {
    if (v == null) return '—';
    if (typeof v === 'number') {
      return Number.isInteger(v) ? String(v) : v.toFixed(2);
    }
    return String(v);
  }

  /** 从拖放数据里取 CSV。优先 files，取不到再退回 items ——
   *  Safari 拖文件夹等来源时 files 会是空的，只看 files 会漏掉。 */
  function pickCsvFiles(dt: DataTransfer | null): File[] {
    if (!dt) return [];
    const all: File[] = dt.files.length
      ? Array.from(dt.files)
      : Array.from(dt.items ?? [])
          .filter((it) => it.kind === 'file')
          .map((it) => it.getAsFile())
          .filter((f): f is File => f != null);
    return all.filter((f) => /\.(csv|txt)$/i.test(f.name));
  }

  /** 把识别接口的异常翻成一句用户能照着做的话。 */
  function detectErrorText(e: unknown): string {
    if (e instanceof DOMException && e.name === 'TimeoutError') {
      return '上传或识别 90 秒没有响应。网络慢或服务一时没响应时可以重选文件重试，也可以直接点预检。';
    }
    if (e instanceof ApiError) return e.message;
    return e instanceof Error ? e.message : String(e);
  }
</script>

{#snippet previewDuration()}
  <span class="tnum">{report?.duration_ms ? `${report.duration_ms} ms` : '—'}</span>
{/snippet}

{#snippet issuesCsv()}
  <!-- eslint-disable svelte/no-navigation-without-resolve -- 后端导出端点，不是 Kit 路由 -->
  <a class="text-accent hover:underline" href={api.issuesCsvUrl(report?.batch_no ?? '')} download>
    下载完整清单（CSV）
  </a>
  <!-- eslint-enable svelte/no-navigation-without-resolve -->
{/snippet}

{#snippet conflictCount()}
  <span class="tnum">{report?.conflicts.length ?? 0} 组</span>
{/snippet}

{#snippet resultDuration()}
  <span class="tnum">{committed?.duration_ms ?? 0} ms</span>
{/snippet}

{#snippet stat(label: string, value: string, tone?: 'accent' | 'danger')}
  <div class="rounded-md border border-line bg-raised px-2 py-1.5">
    <div class="text-[11px] text-faint">{label}</div>
    <div
      class={`tnum text-[15px] font-semibold ${tone === 'accent' ? 'text-accent' : tone === 'danger' ? 'text-danger' : 'text-ink'}`}
    >
      {value}
    </div>
  </div>
{/snippet}

<div class="mx-auto flex max-w-3xl flex-col gap-3">
  <!-- 步骤条 -->
  <div class="flex items-center gap-1 overflow-x-auto">
    {#each STEPS as s, i (s.n)}
      <div class="flex items-center gap-1">
        {#if i > 0}<span class="h-px w-3 bg-line-strong"></span>{/if}
        <button
          disabled={s.n >= step}
          onclick={() => {
            if (s.n < step) step = s.n;
          }}
          class={`flex items-center gap-1 rounded px-1.5 py-0.5 text-[12px] ${
            s.n === step
              ? 'bg-accent-soft font-medium text-accent'
              : s.n < step
                ? 'text-muted hover:bg-raised'
                : 'text-faint'
          }`}
        >
          <span
            class={`tnum grid size-4 place-items-center rounded-full text-[10px] ${
              s.n === step
                ? 'bg-accent text-white'
                : s.n < step
                  ? 'bg-accent-line text-white'
                  : 'bg-raised'
            }`}
          >
            {s.n < step ? '✓' : s.n}
          </span>
          {s.label}
        </button>
      </div>
    {/each}
  </div>

  {#if error}<ErrorBox>{error}</ErrorBox>{/if}

  {#if step === 1}
    <Card>
      <SectionTitle aside={files.length ? `${files.length} 个文件` : undefined}>
        选择 Rond 导出的 CSV
      </SectionTitle>
      <p class="mb-3 text-[12px] leading-relaxed text-muted">
        把四份导出文件一起拖到页面上——地点记录、到访记录、交通记录、天气数据。
        缺哪一份也能导入，只是对应的功能会空着。
      </p>
      <button
        type="button"
        onclick={() => inputEl?.click()}
        class={`grid w-full cursor-pointer place-items-center gap-1 rounded-md border border-dashed px-4 py-10 text-center transition-colors ${
          dragging
            ? 'border-accent bg-accent-soft'
            : 'border-line-strong bg-raised hover:border-accent'
        }`}
      >
        <span class="text-[13px] text-ink">
          {dragging ? '松手就开始识别' : '拖到页面任意位置，或点击选择'}
        </span>
        <span class="text-[11px] text-faint">CSV 文件，单个不超过 64 MB · 选完就开始识别</span>
      </button>
      <input
        bind:this={inputEl}
        type="file"
        multiple
        accept=".csv,text/csv"
        class="hidden"
        onchange={(e) => {
          const list = Array.from(e.currentTarget.files ?? []);
          // 不清空 value，重新选同一批文件不会再触发 change ——
          // 「再试一次」必须真的能再试一次。
          e.currentTarget.value = '';
          if (list.length) void detect(list);
        }}
      />
      {#if files.length}
        <ul class="mt-3 flex flex-col gap-1">
          {#each files as f (f.name)}
            <li class="flex items-center gap-2 rounded border border-line px-2 py-1 text-[12px]">
              <span class="min-w-0 flex-1 truncate">{f.name}</span>
              <span class="tnum shrink-0 text-faint">{bytes(f.size)}</span>
            </li>
          {/each}
        </ul>
      {/if}
      {#if meta.data && !meta.data.has_data}
        <p class="mt-3 text-[12px] text-muted">
          库里还没有数据。导入完成后，时间轴、足迹地图和统计就都能用了。
        </p>
      {/if}
    </Card>
  {/if}

  {#if step === 2}
    <Card>
      <SectionTitle aside={files.length ? `${files.length} 个文件` : undefined}>
        识别结果
      </SectionTitle>
      {#if detecting}
        <div class="flex flex-col items-center gap-2 py-8">
          <Spinner label={`正在上传并识别 ${files.length} 个文件…`} />
          <p class="max-w-sm text-center text-[12px] leading-relaxed text-muted">
            四份 CSV 合计通常一两 MB，正常一两秒出结果。
          </p>
        </div>
      {:else if detected === null}
        <p class="mb-3 text-[12px] leading-relaxed text-muted">
          识别没成功。这不影响导入——预检会把这几份文件重新读一遍，给出完整的行数与问题清单。
        </p>
      {:else}
        <ul class="mb-3 flex flex-col gap-1">
          {#each detected as d (d.file)}
            <li class="flex items-center gap-2 rounded border border-line px-2 py-1.5 text-[13px]">
              <span class="min-w-0 flex-1 truncate">{d.file}</span>
              {#if d.blocking}
                <Badge tone="danger">无法识别</Badge>
              {:else}
                <Badge tone="accent">{d.label}</Badge>
                <span class="tnum text-[11px] text-faint">{d.rows} 行</span>
              {/if}
            </li>
          {/each}
        </ul>
      {/if}
      {#if detected !== null && blocking.length}
        <ErrorBox>
          有 {blocking.length} 个文件认不出类型（缺少必需列），请确认是不是 Rond 的导出文件。
        </ErrorBox>
      {/if}
      <div class="mt-3 flex gap-2">
        <Button variant="ghost" disabled={busy || detecting} onclick={() => resetTo(1)}>
          重选文件
        </Button>
        <Button
          variant="primary"
          disabled={busy || detecting || blocking.length > 0 || files.length === 0}
          onclick={() => void onPreview()}
        >
          {detecting ? '识别中…' : busy ? '预检中…' : `预检 ${files.length} 个文件`}
        </Button>
      </div>
    </Card>
  {/if}

  {#if step === 3 && report}
    <!-- 预检结果 -->
    <Card>
      <SectionTitle aside={previewDuration}>预检结果</SectionTitle>
      <div class="mb-3 grid grid-cols-2 gap-2 sm:grid-cols-4">
        {@render stat('总行数', num(report.totals.rows))}
        {@render stat('待导入', num(report.totals.ready), 'accent')}
        {@render stat('重复跳过', num(report.totals.dup_skip))}
        {@render stat(
          '无法导入',
          num(report.totals.failed),
          previewErrs.length ? 'danger' : undefined
        )}
      </div>
      <table class="w-full text-[12px]">
        <thead class="text-faint">
          <tr class="border-b border-line">
            <th class="py-1 text-left font-normal">文件</th>
            <th class="py-1 text-right font-normal">行数</th>
            <th class="py-1 text-right font-normal">待导入</th>
            <th class="py-1 text-right font-normal">跳过</th>
            <th class="py-1 text-right font-normal">失败</th>
          </tr>
        </thead>
        <tbody class="tnum">
          {#each report.files as f (f.file)}
            <tr class="border-b border-line last:border-0">
              <td class="py-1">
                {f.label}
                <!-- 缺可选列不阻断导入，但对应数据会静默变空，
                     不点出来用户会以为是自己数错了。 -->
                {#if f.missing_opt?.length}
                  <span class="ml-1 text-[11px] text-faint">缺 {f.missing_opt.join('、')}</span>
                {/if}
              </td>
              <td class="py-1 text-right">{f.rows}</td>
              <td class="py-1 text-right">{f.ready}</td>
              <td class="py-1 text-right">{f.dup_skip}</td>
              <td class="py-1 text-right">{f.failed}</td>
            </tr>
          {/each}
        </tbody>
      </table>
    </Card>

    {#if report.highlights.length}
      <Card>
        <SectionTitle>需要注意</SectionTitle>
        <ul class="flex flex-col gap-1.5">
          {#each report.highlights as h, i (i)}
            <li class="flex gap-2 text-[12px] leading-relaxed text-muted">
              <span class="mt-1.5 size-1 shrink-0 rounded-full bg-accent"></span>
              {h}
            </li>
          {/each}
        </ul>
      </Card>
    {/if}

    {#if previewErrs.length || previewWarns.length}
      <Card>
        <SectionTitle aside={issuesCsv}>问题明细</SectionTitle>
        <div class="mb-2 flex gap-2">
          {#if previewErrs.length}<Badge tone="danger">{previewErrs.length} 条错误</Badge>{/if}
          {#if previewWarns.length}<Badge tone="warn">{previewWarns.length} 条提醒</Badge>{/if}
        </div>
        <ul class="flex flex-col gap-1">
          {#each issueGroups as g (g.code)}
            <li class="rounded border border-line px-2 py-1.5">
              <div class="flex items-center gap-2">
                <Badge
                  tone={g.severity === 'error'
                    ? 'danger'
                    : g.severity === 'warn'
                      ? 'warn'
                      : 'neutral'}
                >
                  {g.n} 条
                </Badge>
                <span class="text-[12px] font-medium">{g.sample.message}</span>
              </div>
              <div class="mt-0.5 text-[11px] text-faint">
                例：第 {g.sample.line} 行 · {g.sample.column} · {g.sample.hint}
              </div>
            </li>
          {/each}
        </ul>
        {#if previewErrs.length + previewWarns.length > 200}
          <div class="mt-2 text-[11px] text-faint">只显示前 200 条，完整清单请下载 CSV。</div>
        {/if}
      </Card>
    {/if}

    {#if report.totals.ready === 0 && report.conflicts.length === 0}
      <!-- 灰掉按钮不够：用户面对一个不可点的按钮，并不知道是「全重复了」
           还是「出错了」。重复导入本来就该是 ready=0，这是正常结果，要讲明白。 -->
      <p
        class="rounded-lg border border-line bg-raised px-3 py-2 text-[12px] leading-relaxed text-muted"
      >
        这 {num(report.totals.dup_skip)} 行库里都已经有了，没有新数据要导入。
        {report.totals.failed > 0
          ? `另有 ${num(report.totals.failed)} 行无法导入，见下方问题明细。`
          : '可以直接返回，也可以换一份导出文件再试。'}
      </p>
    {/if}
    <div class="flex gap-2">
      <Button variant="ghost" onclick={() => (step = 2)}>返回</Button>
      <Button
        variant="primary"
        onclick={() => (step = 4)}
        disabled={report.totals.ready === 0 && report.conflicts.length === 0}
      >
        {report.conflicts.length ? `去裁决 ${report.conflicts.length} 组冲突` : '直接导入'}
      </Button>
    </div>
  {/if}

  {#if step === 4 && report}
    <!-- 天气冲突裁决 -->
    <Card>
      <SectionTitle aside={conflictCount}>天气冲突裁决</SectionTitle>
      <p class="mb-3 text-[12px] leading-relaxed text-muted">
        同一地点、同一小时在导出里出现了两份不一样的天气。默认保留<b>已导入</b>的那份；
        想换成新数据，就在下面逐组改。
      </p>
      <div class="mb-3 flex gap-2">
        <Button
          size="sm"
          onclick={() => {
            const next: Record<string, 'old' | 'new'> = {};
            const ov: Record<string, string> = {};
            for (const c of conflicts) {
              next[c.key] = 'old';
              ov[c.key] = 'old';
            }
            pick = next;
            overrides = ov;
          }}
        >
          全部保留已导入
        </Button>
        <Button
          size="sm"
          onclick={() => {
            const next: Record<string, 'old' | 'new'> = {};
            const ov: Record<string, string> = {};
            for (const c of conflicts) {
              next[c.key] = 'new';
              ov[c.key] = 'new';
            }
            pick = next;
            overrides = ov;
          }}
        >
          全部用新数据
        </Button>
      </div>
      {#if report.conflicts.length === 0}
        <Empty>没有需要裁决的冲突</Empty>
      {:else}
        <ul class="flex max-h-96 flex-col gap-2 overflow-y-auto pr-1">
          {#each report.conflicts as c (c.key)}
            <li class="rounded border border-line px-2 py-1.5">
              <div class="mb-1 flex items-baseline gap-2">
                <span class="text-[12px] font-medium">{c.place_name}</span>
                <span class="tnum text-[11px] text-faint">{c.hour}</span>
                <div class="ml-auto flex gap-1">
                  {#each conflictSides as side (side)}
                    <button
                      onclick={() => {
                        pick = { ...pick, [c.key]: side };
                        overrides = { ...overrides, [c.key]: side };
                      }}
                      class={`rounded px-1.5 py-0.5 text-[11px] ${
                        (pick[c.key] ?? 'old') === side
                          ? 'bg-accent text-white'
                          : 'bg-raised text-muted hover:text-ink'
                      }`}
                    >
                      {side === 'old' ? '已导入' : '新数据'}
                    </button>
                  {/each}
                </div>
              </div>
              <table class="w-full text-[11px]">
                <tbody>
                  {#each c.diffs as d (d.field)}
                    <tr class="border-t border-line">
                      <td class="py-0.5 text-faint">{d.label}</td>
                      <td class="tnum py-0.5 text-right">{fmt(d.old)}</td>
                      <td class="tnum py-0.5 text-right">{fmt(d.new)}</td>
                    </tr>
                  {/each}
                </tbody>
              </table>
            </li>
          {/each}
        </ul>
      {/if}
    </Card>
    <div class="flex gap-2">
      <Button variant="ghost" onclick={() => (step = 3)} disabled={busy}>返回</Button>
      <Button variant="primary" onclick={() => void onCommit()} disabled={busy}>
        {busy ? '正在导入…' : `导入 ${num(report.totals.ready)} 行`}
      </Button>
    </div>
  {/if}

  {#if step === 5 && report}
    <Card>
      <SectionTitle>正在写入</SectionTitle>
      <div class="flex flex-col items-center gap-2 py-8">
        <Spinner label={`正在写入 ${num(report.totals.ready)} 行`} />
        <p class="max-w-sm text-center text-[12px] leading-relaxed text-muted">
          整批数据在**一个事务**里写入：中途任何一处出错都会整体回滚，
          不会出现「地点进了、到访没进」的半截状态。
        </p>
        <p class="tnum text-[11px] text-faint">批次 {report.batch_no}</p>
        <Button variant="ghost" onclick={() => abort?.abort()} disabled={!abort}>取消导入</Button>
      </div>
    </Card>
  {/if}

  {#if step === 6 && committed}
    <!-- 导入完成 -->
    <Card>
      <SectionTitle aside={resultDuration}>导入完成</SectionTitle>
      <div class="mb-3 grid grid-cols-2 gap-2 sm:grid-cols-4">
        {@render stat('写入', num(committed.totals.inserted), 'accent')}
        {@render stat('跳过', num(committed.totals.skipped + committed.totals.dup_skip))}
        {@render stat('失败', num(committed.totals.failed))}
        {@render stat('总行数', num(committed.totals.rows))}
      </div>
      <ul class="flex flex-col gap-1">
        {#each committed.files as f (f.file)}
          <li class="flex items-center gap-2 text-[12px]">
            <span class="min-w-0 flex-1 truncate">{f.label}</span>
            <span class="tnum text-muted">
              新增 {f.inserted} · 跳过 {f.skipped + f.dup_skip}
            </span>
          </li>
        {/each}
      </ul>
    </Card>
    <Card>
      <SectionTitle>后悔药</SectionTitle>
      <p class="mb-2 text-[12px] leading-relaxed text-muted">
        这一批写进去的数据可以整批撤销。只删本批次写入的记录，其它批次不受影响。
      </p>
      <Button variant="danger" onclick={() => void onRollback()} disabled={busy}>
        {busy ? '撤销中…' : `撤销批次 ${committed.batch_no}`}
      </Button>
    </Card>
  {/if}
</div>
