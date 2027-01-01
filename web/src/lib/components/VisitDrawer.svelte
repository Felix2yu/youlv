<script lang="ts">
  import { api } from '../api';
  import { useAsync } from '../async.svelte';
  import type { Activity, VisitDetail as VisitDetailData } from '../types';
  import ErrorBox from './ErrorBox.svelte';
  import Spinner from './Spinner.svelte';
  import VisitDetailView from './VisitDetailView.svelte';

  /**
   * 到访详情抽屉。
   *
   * 为什么是抽屉而不是独立页面：应用只有六个路由，加第七个要动导航、
   * 路由表与深链规则三处；而抽屉能保留「从时间轴某条点进来」的上下文，
   * 关掉即回到原处。深链由调用方把 ?visit=<id> 写进 URL 实现。
   *
   * 详情里同时是唯一能改单条记录的地方：备注、活动、标签、离开时间都能改，
   * 也可以整条删掉。以前这些只能在 CSV 里改完重导，等于没有编辑能力。
   */
  let {
    id,
    onClose,
    onChanged
  }: { id: number | null; onClose: () => void; onChanged?: () => void } = $props();

  const detail = useAsync<VisitDetailData | null>(
    () => (id ? api.visit(id) : Promise.resolve(null)),
    () => [id]
  );
  const weather = useAsync(
    () =>
      id && detail.data
        ? api.weather(detail.data.place_id, detail.data.arrived_at)
        : Promise.resolve(null),
    () => [id, detail.data?.place_id, detail.data?.arrived_at]
  );
  const activities = useAsync<Activity[]>(
    () => api.activities(),
    () => []
  );
</script>

{#if id !== null}
  <div class="fixed inset-0 z-20 flex justify-end" role="dialog" aria-modal="true">
    <button class="absolute inset-0 bg-black/25" onclick={onClose} aria-label="关闭详情"></button>
    <aside
      class="relative flex h-full w-full max-w-sm flex-col overflow-y-auto border-l border-line bg-surface shadow-xl"
    >
      <header
        class="sticky top-0 flex items-center gap-2 border-b border-line bg-surface px-3 py-2"
      >
        <span class="text-[13px] font-semibold">到访详情</span>
        <button
          onclick={onClose}
          class="ml-auto rounded px-1.5 py-0.5 text-[13px] text-muted hover:bg-raised hover:text-ink"
        >
          关闭
        </button>
      </header>

      <div class="flex-1 px-3 py-3">
        {#if detail.loading}
          <Spinner label="正在读取" />
        {:else if detail.error}
          <ErrorBox>{detail.error}</ErrorBox>
        {:else if !detail.data}
          <div class="py-8 text-center text-[13px] text-muted">没有这条到访</div>
        {:else}
          <VisitDetailView
            d={detail.data}
            weather={weather.data}
            activities={activities.data ?? []}
            onSaved={() => {
              detail.reload();
              onChanged?.();
            }}
            onDeleted={() => {
              onClose();
              onChanged?.();
            }}
          />
        {/if}
      </div>
    </aside>
  </div>
{/if}
