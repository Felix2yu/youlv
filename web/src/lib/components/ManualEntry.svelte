<script lang="ts">
  import { api } from '../api';
  import { localInputToUnix } from '../format';
  import type { Activity } from '../types';
  import Button from './Button.svelte';
  import ErrorBox from './ErrorBox.svelte';

  /**
   * 手动记一笔。
   *
   * 这个入口是补「只有导入」的结构性缺口：以前录错一条只能整批回滚重导，
   * 临时想补一段行程则完全没办法。表单刻意只留必需的几项——时间、地点名，
   * 其余（活动、备注、标签、坐标）都可空着，空着不影响入库。
   */
  let {
    activities,
    defaultDate,
    onClose,
    onDone
  }: {
    activities: Activity[];
    defaultDate: string;
    onClose: () => void;
    onDone: () => void;
  } = $props();

  // 抵达时间默认取打开弹窗那天的 09:00，之后切换日期不冲掉已填内容。
  // 顶层直读 prop 会触发 state_referenced_locally，包一层函数读取即为初值快照。
  const initDate = (() => defaultDate)();
  let name = $state('');
  let arrived = $state(`${initDate}T09:00`);
  let minutes = $state('60');
  let activity = $state('');
  let note = $state('');
  let tags = $state('');
  let city = $state('');
  let coord = $state('');
  let busy = $state(false);
  let err = $state<string | null>(null);

  async function submit() {
    err = null;
    const arrivedAt = localInputToUnix(arrived);
    if (!arrivedAt) {
      err = '先填抵达时间';
      return;
    }
    const trimmed = name.trim();
    if (!trimmed) {
      err = '地点名不能为空';
      return;
    }
    let lat: number | undefined;
    let lon: number | undefined;
    if (coord.trim()) {
      // 「31.23, 121.47」这种写法比两个输入框顺手，粘贴自地图也常见。
      const m = coord
        .split(/[,，\s]+/)
        .filter(Boolean)
        .map(Number);
      if (m.length !== 2 || !m.every((n) => Number.isFinite(n))) {
        err = '坐标要写成「纬度, 经度」，例如 31.2304, 121.4737';
        return;
      }
      [lat, lon] = m;
    }
    const mins = Number(minutes);
    const departedAt = mins > 0 ? arrivedAt + Math.round(mins * 60) : undefined;

    busy = true;
    try {
      await api.createVisit({
        place_name: trimmed,
        arrived_at: arrivedAt,
        departed_at: departedAt,
        activity,
        note,
        city: city.trim(),
        tags: tags
          .split(/[,，\s]+/)
          .map((t) => t.trim())
          .filter(Boolean),
        lat,
        lon
      });
      onDone();
    } catch (e) {
      err = e instanceof Error ? e.message : String(e);
    } finally {
      busy = false;
    }
  }

  const input =
    'h-8 w-full rounded-md border border-line-strong bg-surface px-2 text-[13px] text-ink placeholder:text-faint';

  // 弹窗打开时焦点落到「地点」（原 React 的 autoFocus）。
  // 动态插入的元素靠 HTML autofocus 不一定生效，这里显式聚焦。
  let nameEl = $state<HTMLInputElement | null>(null);
  $effect(() => {
    nameEl?.focus();
  });
</script>

<div class="fixed inset-0 z-30 flex items-start justify-center overflow-y-auto p-4 sm:items-center">
  <button class="absolute inset-0 bg-black/25" onclick={onClose} aria-label="关闭"></button>
  <div
    class="relative w-full max-w-md rounded-[var(--radius-card)] border border-line bg-surface p-3 shadow-xl"
    role="dialog"
    aria-modal="true"
  >
    <div class="mb-2 flex items-baseline justify-between">
      <h2 class="text-[13px] font-semibold">手动记一笔</h2>
      <button
        onclick={onClose}
        class="rounded px-1.5 py-0.5 text-[12px] text-muted hover:bg-raised hover:text-ink"
      >
        取消
      </button>
    </div>

    <div class="flex flex-col gap-2">
      <label class="flex flex-col gap-1">
        <span class="text-[11px] text-faint">地点</span>
        <input
          bind:this={nameEl}
          bind:value={name}
          placeholder="例如：楼下那家面馆"
          class={input}
        />
      </label>

      <div class="grid grid-cols-2 gap-2">
        <label class="flex flex-col gap-1">
          <span class="text-[11px] text-faint">抵达时间</span>
          <input type="datetime-local" bind:value={arrived} class={input} />
        </label>
        <label class="flex flex-col gap-1">
          <span class="text-[11px] text-faint">停留（分钟）</span>
          <input type="number" min="0" bind:value={minutes} class={input} />
        </label>
      </div>

      <div class="grid grid-cols-2 gap-2">
        <label class="flex flex-col gap-1">
          <span class="text-[11px] text-faint">活动</span>
          <select bind:value={activity} class={input}>
            <option value="">未分类</option>
            {#each activities as a (a.name)}
              <option value={a.name}>{a.name}</option>
            {/each}
          </select>
        </label>
        <label class="flex flex-col gap-1">
          <span class="text-[11px] text-faint">城市</span>
          <input bind:value={city} placeholder="可留空" class={input} />
        </label>
      </div>

      <label class="flex flex-col gap-1">
        <span class="text-[11px] text-faint">
          坐标<span class="ml-1 text-faint/80">· 选填，填了才会上地图</span>
        </span>
        <input bind:value={coord} placeholder="31.2304, 121.4737" class={input} />
      </label>

      <label class="flex flex-col gap-1">
        <span class="text-[11px] text-faint">
          标签<span class="ml-1 text-faint/80">· 空格或逗号分隔</span>
        </span>
        <input bind:value={tags} placeholder="可选" class={input} />
      </label>

      <label class="flex flex-col gap-1">
        <span class="text-[11px] text-faint">备注</span>
        <textarea
          bind:value={note}
          rows="2"
          placeholder="可选"
          class={`${input} h-auto resize-none py-1.5`}></textarea>
      </label>

      {#if err}<ErrorBox>{err}</ErrorBox>{/if}

      <div class="mt-1 flex items-center justify-end gap-2">
        <span class="mr-auto text-[11px] text-faint">时间按东八区记，与导入的数据同一口径</span>
        <Button variant="ghost" onclick={onClose}>取消</Button>
        <Button variant="primary" onclick={submit} disabled={busy}>
          {busy ? '保存中' : '保存'}
        </Button>
      </div>
    </div>
  </div>
</div>
