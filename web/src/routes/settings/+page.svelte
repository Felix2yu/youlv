<script lang="ts">
  import { getContext } from 'svelte';
  import { api, getToken, setToken } from '../../lib/api';
  import { useAsync, type Async } from '../../lib/async.svelte';
  import { num, ymd } from '../../lib/format';
  import { go } from '../../lib/nav';
  import { theme, type Theme } from '../../lib/theme.svelte';
  import type { ImportRow, Meta, Report, Settings as SettingsData } from '../../lib/types';
  import Badge from '../../lib/components/Badge.svelte';
  import Button from '../../lib/components/Button.svelte';
  import Card from '../../lib/components/Card.svelte';
  import Empty from '../../lib/components/Empty.svelte';
  import ErrorBox from '../../lib/components/ErrorBox.svelte';
  import SectionTitle from '../../lib/components/SectionTitle.svelte';
  import Spinner from '../../lib/components/Spinner.svelte';

  const meta = getContext<Async<Meta>>('meta');

  const THEMES: { v: Theme; label: string }[] = [
    { v: 'light', label: '浅色' },
    { v: 'dark', label: '深色' },
    { v: 'auto', label: '跟随系统' }
  ];

  const STATUS_TEXT: Record<string, string> = {
    preview: '待确认',
    running: '进行中',
    success: '已完成',
    failed: '失败',
    rolled_back: '已撤销'
  };

  /**
   * 底图预设。
   *
   * 只放实测能直连的源：CARTO / OSM 在国内多地是直接超时（连不上也不报错，
   * 地图就是一片白），所以不作为可选项。两个预设都是高德的瓦片，坐标系
   * 必须一起切到 GCJ-02，否则点位会整体偏移。
   */
  const TILE_PRESETS = [
    {
      label: '高德路网',
      url: 'https://webrd0{s}.is.autonavi.com/appmaptile?lang=zh_cn&size=1&scale=1&style=8&x={x}&y={y}&z={z}',
      subdomains: '1,2,3,4',
      maxZoom: 18,
      attribution: '© 高德地图',
      frame: 'gcj02'
    },
    {
      label: '高德卫星',
      url: 'https://webst0{s}.is.autonavi.com/appmaptile?lang=zh_cn&size=1&scale=1&style=6&x={x}&y={y}&z={z}',
      subdomains: '1,2,3,4',
      maxZoom: 18,
      attribution: '© 高德地图',
      frame: 'gcj02'
    }
  ] as const;

  // ---- 导入历史 ----
  const list = useAsync<ImportRow[]>(
    () => api.imports(50),
    () => []
  );
  let busy = $state<string | null>(null);
  let err = $state<string | null>(null);
  let expanded = $state<string | null>(null);

  // 批次详情：文件级统计与问题清单（原 BatchDetail 组件，随展开的批次取数）
  const rep = useAsync<Report | null>(
    () => (expanded ? api.report(expanded) : Promise.resolve(null)),
    () => [expanded]
  );
  const issues = useAsync(
    () => (expanded ? api.issues(expanded) : Promise.resolve(null)),
    () => [expanded]
  );
  const repData = $derived(rep.data);
  const issuesData = $derived(issues.data);

  async function rollback(batchNo: string) {
    busy = batchNo;
    err = null;
    try {
      await api.rollback(batchNo);
      list.reload();
    } catch (e) {
      err = e instanceof Error ? e.message : String(e);
    } finally {
      busy = null;
    }
  }

  async function removeBatch(batchNo: string) {
    busy = batchNo;
    err = null;
    try {
      await api.deleteImport(batchNo);
      if (expanded === batchNo) expanded = null;
      list.reload();
    } catch (e) {
      err = e instanceof Error ? e.message : String(e);
    } finally {
      busy = null;
    }
  }

  // ---- 地图与显示 ----
  const set = useAsync<SettingsData>(
    () => api.settings(),
    () => []
  );
  const s = $derived(set.data);
  let mapErr = $state<string | null>(null);
  let mapSaving = $state(false);

  async function patch(p: Partial<SettingsData>) {
    mapSaving = true;
    mapErr = null;
    try {
      await api.updateSettings(p);
      set.reload();
    } catch (e) {
      mapErr = e instanceof Error ? e.message : String(e);
    } finally {
      mapSaving = false;
    }
  }

  function applyPreset(p: (typeof TILE_PRESETS)[number]) {
    if (!s) return;
    void patch({
      map: {
        ...s.map,
        tiles_url: p.url,
        tiles_subdomains: p.subdomains,
        tiles_max_zoom: p.maxZoom,
        tiles_attribution: p.attribution,
        frame: p.frame
      }
    });
  }

  function clearTiles() {
    if (!s) return;
    void patch({ map: { ...s.map, tiles_url: '' } });
  }

  function saveTilesUrl(v: string) {
    if (!s || v === s.map.tiles_url) return;
    void patch({ map: { ...s.map, tiles_url: v } });
  }

  function setFrame(v: string) {
    if (!s) return;
    void patch({ map: { ...s.map, frame: v } });
  }

  function setApprox(approx: boolean) {
    void patch({ weather: { approx } });
  }

  // ---- 清空数据 ----
  let confirming = $state(false);
  let purgeBusy = $state(false);
  let purgeErr = $state<string | null>(null);

  // 只有确实有数据时才把危险按钮亮出来；加载中（meta 为 null）不当成空库。
  const empty = $derived(
    meta.data != null &&
      !meta.data.has_data &&
      meta.data.visits === 0 &&
      meta.data.places === 0 &&
      meta.data.trips === 0
  );

  async function run() {
    purgeBusy = true;
    purgeErr = null;
    try {
      await api.purge();
      confirming = false;
      meta.reload();
      // 清空之后最该做的事就是重新导入，直接把人送到导入页。
      go('/import');
    } catch (e) {
      purgeErr = e instanceof Error ? e.message : String(e);
    } finally {
      purgeBusy = false;
    }
  }

  // ---- 访问令牌 ----
  let tokenVal = $state(getToken());
  let tokenSaved = $state(false);
</script>

{#snippet historyAside()}
  <span class="tnum">{(list.data ?? []).length} 批</span>
{/snippet}

{#snippet mapSavingAside()}
  <Spinner />
{/snippet}

{#snippet kv(k: string, v: string)}
  <div class="flex items-baseline justify-between gap-2 border-b border-line py-0.5">
    <dt class="text-muted">{k}</dt>
    <dd class="tnum">{v}</dd>
  </div>
{/snippet}

<div class="mx-auto flex max-w-3xl flex-col gap-3">
  <Card>
    <SectionTitle>外观</SectionTitle>
    <div class="flex gap-1.5">
      {#each THEMES as t (t.v)}
        <button
          onclick={() => theme.set(t.v)}
          class={`rounded-md border px-3 py-1 text-[12px] ${
            theme.choice === t.v
              ? 'border-accent bg-accent-soft text-accent'
              : 'border-line-strong bg-surface text-muted hover:text-ink'
          }`}
        >
          {t.label}
        </button>
      {/each}
    </div>
  </Card>

  <Card>
    <SectionTitle aside={mapSaving ? mapSavingAside : undefined}>地图与显示</SectionTitle>
    {#if mapErr}<ErrorBox>{mapErr}</ErrorBox>{/if}
    {#if set.loading || !s}
      <Spinner />
    {:else}
      <div class="flex flex-col gap-3">
        <div>
          <label for="tiles-url" class="mb-1 block text-[12px] text-muted">底图瓦片地址</label>
          <!-- 预设比让人手填 URL 现实得多：瓦片地址是长串带占位符的，
               填错一个字符就是一片空白，而界面看不出错在哪。 -->
          <div class="mb-1.5 flex flex-wrap gap-1.5">
            {#each TILE_PRESETS as p (p.label)}
              <button
                onclick={() => applyPreset(p)}
                class={`rounded-md border px-2 py-0.5 text-[12px] ${s.map.tiles_url === p.url ? 'border-accent bg-accent-soft text-accent' : 'border-line-strong bg-surface text-muted hover:text-ink'}`}
              >
                {p.label}
              </button>
            {/each}
            <button
              onclick={clearTiles}
              class="rounded-md border border-line-strong bg-surface px-2 py-0.5 text-[12px] text-muted hover:text-ink"
            >
              关闭底图
            </button>
          </div>
          <input
            id="tiles-url"
            value={s.map.tiles_url}
            onblur={(e) => saveTilesUrl(e.currentTarget.value)}
            placeholder="留空则只保留自绘层"
            class="h-8 w-full rounded-md border border-line-strong bg-surface px-2 text-[12px] placeholder:text-faint"
          />
          <p class="mt-1 text-[11px] leading-relaxed text-faint">
            支持 {'{s}'}
            {'{z}'}
            {'{x}'}
            {'{y}'} 占位符。留空即不提供底图，只用自绘层。 国内网络访问不了境外的瓦片服务，预设里这两个是实测能直连的；
            想用自己的瓦片（天地图、自建服务）直接改上面的地址即可。
          </p>
        </div>

        <div class="flex flex-wrap items-center gap-3">
          <label class="flex items-center gap-1.5 text-[12px] text-muted">
            地图坐标系
            <select
              value={s.map.frame}
              onchange={(e) => setFrame(e.currentTarget.value)}
              class="h-7 rounded-md border border-line-strong bg-surface px-1.5 text-[12px]"
            >
              <option value="wgs84">WGS-84</option>
              <option value="gcj02">GCJ-02（国内底图）</option>
            </select>
          </label>
          <label class="flex items-center gap-1.5 text-[12px] text-muted">
            <input
              type="checkbox"
              checked={s.weather.approx}
              onchange={(e) => setApprox(e.currentTarget.checked)}
              class="size-3.5 accent-[var(--color-accent)]"
            />
            允许用邻近时刻的天气近似
          </label>
        </div>
      </div>
    {/if}
  </Card>

  <Card>
    <SectionTitle>数据</SectionTitle>
    <dl class="grid grid-cols-2 gap-x-4 gap-y-1 text-[12px] sm:grid-cols-3">
      {@render kv('到访', num(meta.data?.visits ?? 0))}
      {@render kv('地点', num(meta.data?.places ?? 0))}
      {@render kv('交通', num(meta.data?.trips ?? 0))}
      {@render kv('天气', num(meta.data?.weather ?? 0))}
      {@render kv('城市', num(meta.data?.cities ?? 0))}
      {@render kv('活动类型', num(meta.data?.activities ?? 0))}
    </dl>
    {#if meta.data?.first_date}
      <div class="mt-2 text-[12px] text-muted">
        覆盖 {meta.data.first_date} 至 {meta.data.last_date}
      </div>
    {/if}
    <p class="mt-3 text-[12px] leading-relaxed text-muted">
      导数不必走命令行：直接下载一份 CSV（含 WGS-84 与 GCJ-02 两套坐标）——
    </p>
    <div class="mt-1 flex flex-wrap items-center gap-2">
      <!-- eslint-disable svelte/no-navigation-without-resolve -- 后端导出端点，不是 Kit 路由 -->
      <a
        href={api.exportVisitsUrl()}
        download
        class="inline-flex h-7 items-center rounded-md border border-line-strong bg-surface px-2 text-[12px] font-medium text-ink hover:bg-raised"
      >
        导出全部到访
      </a>
      <!-- eslint-enable svelte/no-navigation-without-resolve -->
      <span class="text-[11px] text-faint">最多 5 万条</span>
    </div>
    <p class="mt-3 text-[12px] leading-relaxed text-muted">
      整库备份走命令行，它会在不锁库的情况下生成一份完整副本：
    </p>
    <pre
      class="mt-1 overflow-x-auto rounded border border-line bg-raised px-2 py-1.5 text-[11px] text-muted">youlv backup &gt; youlv-备份.db</pre>
  </Card>

  <Card>
    <SectionTitle>访问令牌</SectionTitle>
    <p class="mb-2 text-[12px] leading-relaxed text-muted">
      服务端启动时设了 <code class="text-ink">YOULV_TOKEN</code>
      才需要填。令牌只保存在这台设备的浏览器里， 不会上传；填完刷新页面生效。
    </p>
    <div class="flex flex-wrap items-center gap-2">
      <input
        type="password"
        bind:value={tokenVal}
        oninput={() => (tokenSaved = false)}
        placeholder="未设置"
        class="h-8 min-w-0 flex-1 rounded-md border border-line-strong bg-surface px-2 text-[13px] placeholder:text-faint"
      />
      <Button
        variant="primary"
        onclick={() => {
          setToken(tokenVal.trim());
          tokenSaved = true;
        }}
      >
        保存
      </Button>
      <Button
        variant="ghost"
        onclick={() => {
          setToken('');
          tokenVal = '';
          tokenSaved = true;
        }}
      >
        清除
      </Button>
    </div>
    {#if tokenSaved}
      <div class="mt-2 text-[12px] text-muted">已保存，刷新页面后按新令牌访问。</div>
    {/if}
  </Card>

  <Card>
    <SectionTitle aside={historyAside}>导入历史</SectionTitle>
    {#if err}<ErrorBox>{err}</ErrorBox>{/if}
    {#if list.loading}
      <Spinner />
    {:else if (list.data ?? []).length === 0}
      <Empty>还没有导入过数据</Empty>
    {:else}
      <ul class="flex flex-col gap-1">
        {#each list.data ?? [] as r (r.batch_no)}
          <li class="rounded border border-line">
            <div class="flex flex-wrap items-center gap-2 px-2 py-1.5">
              <button
                onclick={() => (expanded = expanded === r.batch_no ? null : r.batch_no)}
                class="text-[12px] text-muted hover:text-ink"
                title={expanded === r.batch_no ? '收起详情' : '展开详情'}
              >
                {expanded === r.batch_no ? '▾' : '▸'}
              </button>
              <span class="tnum text-[12px] text-muted">{ymd(r.created_at)}</span>
              <Badge
                tone={r.status === 'success'
                  ? 'accent'
                  : r.status === 'failed'
                    ? 'danger'
                    : 'neutral'}
              >
                {STATUS_TEXT[r.status] ?? r.status}
              </Badge>
              <span class="tnum text-[11px] text-faint">{r.batch_no}</span>
              <span class="tnum ml-auto text-[11px] text-muted">
                {num(r.rows_total)} 行 · 新增 {num(r.rows_inserted)} · 跳过 {num(r.rows_skipped)}
              </span>
              {#if r.status === 'success'}
                <Button
                  size="sm"
                  variant="danger"
                  disabled={busy === r.batch_no}
                  onclick={() => void rollback(r.batch_no)}
                >
                  {busy === r.batch_no ? '撤销中…' : '撤销'}
                </Button>
              {:else}
                <Button
                  size="sm"
                  variant="plain"
                  disabled={busy === r.batch_no}
                  onclick={() => void removeBatch(r.batch_no)}
                  title="删除这一批的审计记录（不删业务数据）"
                >
                  {busy === r.batch_no ? '删除中…' : '删记录'}
                </Button>
              {/if}
            </div>
            {#if expanded === r.batch_no}
              <div class="border-t border-line px-2 py-2">
                {#if rep.loading}
                  <Spinner />
                {:else if rep.error}
                  <ErrorBox>{rep.error}</ErrorBox>
                {:else if repData}
                  <div class="tnum mb-1 flex flex-wrap gap-x-3 gap-y-0.5 text-[11px] text-muted">
                    <span>待导入 {num(repData.totals.ready)}</span>
                    <span>重复跳过 {num(repData.totals.dup_skip)}</span>
                    <span>写入 {num(repData.totals.inserted)}</span>
                    <span>失败 {num(repData.totals.failed)}</span>
                    {#if repData.totals.promoted}
                      <span>桩升级 {num(repData.totals.promoted)}</span>
                    {/if}
                    <span>冲突 {num(repData.conflicts.length)} 组</span>
                  </div>

                  {#if repData.highlights.length}
                    <ul class="mb-1 flex flex-col gap-0.5">
                      {#each repData.highlights.slice(0, 6) as h, i (i)}
                        <li class="flex gap-1.5 text-[11px] leading-relaxed text-muted">
                          <span class="mt-1 size-1 shrink-0 rounded-full bg-accent"></span>
                          {h}
                        </li>
                      {/each}
                    </ul>
                  {/if}

                  {#if issuesData}
                    <div>
                      <div class="tnum mb-1 text-[11px] text-faint">
                        问题 {num(issuesData.total)} 条
                        {issuesData.total > issuesData.items.length
                          ? `（显示前 ${issuesData.items.length} 条）`
                          : ''}
                      </div>
                      <ul class="flex max-h-48 flex-col gap-0.5 overflow-y-auto">
                        {#each issuesData.items.slice(0, 50) as it, i (i)}
                          <li class="flex gap-1.5 text-[11px] text-muted">
                            <Badge
                              tone={it.severity === 'error'
                                ? 'danger'
                                : it.severity === 'warn'
                                  ? 'warn'
                                  : 'neutral'}
                            >
                              {it.kind || '—'}
                            </Badge>
                            <span class="min-w-0 flex-1 truncate">
                              第 {it.line} 行 · {it.message}
                            </span>
                          </li>
                        {/each}
                      </ul>
                      <!-- eslint-disable svelte/no-navigation-without-resolve -- 后端导出端点，不是 Kit 路由 -->
                      <a
                        class="mt-1 inline-block text-[11px] text-accent hover:underline"
                        href={api.issuesCsvUrl(r.batch_no)}
                        download
                      >
                        下载完整清单（CSV）
                      </a>
                      <!-- eslint-enable svelte/no-navigation-without-resolve -->
                    </div>
                  {/if}
                {/if}
              </div>
            {/if}
          </li>
        {/each}
      </ul>
    {/if}
  </Card>

  <Card>
    <SectionTitle>清空数据</SectionTitle>
    {#if purgeErr}<ErrorBox>{purgeErr}</ErrorBox>{/if}
    <p class="text-[12px] leading-relaxed text-muted">
      把导入进来的数据和导入历史一起删掉，回到空库；主题、底图这些设置项保留。
      清空前想留底，先用上面那条 <code>youlv backup</code> 导一份。
    </p>
    {#if empty}
      <p class="mt-2 text-[12px] text-faint">库里现在没有数据。</p>
    {:else if confirming}
      <div class="mt-3 rounded-md border border-danger/40 bg-danger-soft px-3 py-2">
        <p class="text-[12px] leading-relaxed text-danger">
          将删除 {num(meta.data?.visits ?? 0)} 次到访、{num(meta.data?.places ?? 0)} 个地点、{num(
            meta.data?.trips ?? 0
          )} 段交通、{num(meta.data?.weather ?? 0)} 条天气，以及全部批次与问题记录。
          <b> 不可撤销。</b>
        </p>
        <div class="mt-2 flex gap-2">
          <Button variant="danger" disabled={purgeBusy} onclick={() => void run()}>
            {purgeBusy ? '清空中…' : '确认清空'}
          </Button>
          <Button variant="ghost" disabled={purgeBusy} onclick={() => (confirming = false)}>
            取消
          </Button>
        </div>
      </div>
    {:else}
      <Button variant="danger" class="mt-3" onclick={() => (confirming = true)}>
        清空全部数据…
      </Button>
    {/if}
  </Card>
</div>
