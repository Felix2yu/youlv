<script lang="ts">
  import { api } from '../api';
  import { localInputToUnix, unixToLocalInput } from '../format';
  import type { Activity, VisitDetail } from '../types';
  import Button from './Button.svelte';
  import ErrorBox from './ErrorBox.svelte';

  /** 单条编辑。只开放「改起来不会破坏统计口径」的几个字段。 */
  let {
    d,
    activities,
    onCancel,
    onSaved
  }: {
    d: VisitDetail;
    activities: Activity[];
    onCancel: () => void;
    onSaved: () => void;
  } = $props();

  // 表单初值只在挂载时取一次：编辑期间上游刷新不应冲掉正在输入的内容。
  // 顶层直读 prop 会触发 state_referenced_locally，包一层函数读取即为初值快照。
  const init = (() => d)();
  let activity = $state(init.activity ?? '');
  let note = $state(init.note ?? '');
  let tags = $state((init.tags ?? []).join(' '));
  let departed = $state(unixToLocalInput(init.departed_at));
  let busy = $state(false);
  let err = $state<string | null>(null);

  async function save() {
    err = null;
    let dep: number | undefined;
    if (departed) {
      const v = localInputToUnix(departed);
      if (v == null) {
        err = '离开时间格式不对';
        return;
      }
      if (v <= d.arrived_at) {
        err = '离开时间要晚于抵达时间';
        return;
      }
      dep = v;
    }
    busy = true;
    try {
      await api.updateVisit(d.id, {
        activity,
        note,
        tags: tags
          .split(/[,，\s]+/)
          .map((t) => t.trim())
          .filter(Boolean),
        // 空串表示「清除离开时间」——后端 patch 里 null 才是不改。
        departed_at: dep ?? 0
      });
      onSaved();
    } catch (e) {
      err = e instanceof Error ? e.message : String(e);
    } finally {
      busy = false;
    }
  }

  const input =
    'h-8 w-full rounded-md border border-line-strong bg-surface px-2 text-[13px] text-ink placeholder:text-faint';
</script>

<div class="flex flex-col gap-2 rounded-md border border-line bg-raised/50 p-2">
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
      <span class="text-[11px] text-faint">离开时间</span>
      <input type="datetime-local" bind:value={departed} class={input} />
    </label>
  </div>
  <label class="flex flex-col gap-1">
    <span class="text-[11px] text-faint">标签 · 空格分隔</span>
    <input bind:value={tags} class={input} />
  </label>
  <label class="flex flex-col gap-1">
    <span class="text-[11px] text-faint">备注</span>
    <textarea bind:value={note} rows={2} class={`${input} h-auto resize-none py-1.5`}></textarea>
  </label>
  {#if err}<ErrorBox>{err}</ErrorBox>{/if}
  <div class="flex justify-end gap-2">
    <Button size="sm" variant="ghost" onclick={onCancel} disabled={busy}>取消</Button>
    <Button size="sm" variant="primary" onclick={save} disabled={busy}>
      {busy ? '保存中' : '保存'}
    </Button>
  </div>
</div>
