<script lang="ts">
  import { api } from '../../lib/api';
  import { useAsync } from '../../lib/async.svelte';
  import { go } from '../../lib/nav';
  import type { MapPoint } from '../../lib/types';
  import CanvasMap from '../../lib/components/CanvasMap.svelte';
  import Card from '../../lib/components/Card.svelte';
  import Empty from '../../lib/components/Empty.svelte';
  import ErrorBox from '../../lib/components/ErrorBox.svelte';
  import LeafletMap from '../../lib/components/LeafletMap.svelte';
  import Spinner from '../../lib/components/Spinner.svelte';

  type Layer = 'canvas' | 'leaflet';

  const LAYER_KEY = 'youlv.maplayer';

  const bounds = useAsync(
    () => api.mapBounds(),
    () => []
  );
  const tiles = useAsync(
    () => api.tiles(),
    () => []
  );
  let selected = $state<MapPoint | null>(null);

  // 瓦片地址为空表示不提供底图（用户可以在设置里清空它），
  // 这时只留自绘层，不给一个点了没反应的按钮。
  const hasTiles = $derived((tiles.data?.url_template ?? '') !== '');

  // 默认用底图：自绘层只有经纬网格和几个圈，第一眼看上去就像「地图没加载出来」。
  // 用户上次选过哪层就记住哪层；但如果底图被关掉了，就落到自绘。
  // （顶层语句只在初始化跑一次，与原 useState 初始化等价。）
  const savedLayer = localStorage.getItem(LAYER_KEY);
  let layer = $state<Layer>(
    savedLayer === 'canvas' || savedLayer === 'leaflet' ? savedLayer : 'leaflet'
  );

  function pickLayer(v: Layer) {
    layer = v;
    try {
      localStorage.setItem(LAYER_KEY, v);
    } catch {
      // 隐私模式写不了就算了，不影响本次使用
    }
  }

  const effective = $derived<Layer>(hasTiles ? layer : 'canvas');
  const layerOptions = $derived(
    (hasTiles ? (['canvas', 'leaflet'] as Layer[]) : (['canvas'] as Layer[])).map((v) => ({
      v,
      label: v === 'canvas' ? '自绘' : '底图'
    }))
  );

  function select(p: MapPoint | null) {
    selected = p;
  }

  function openSettings() {
    go('/settings');
  }
</script>

<div class="flex flex-col gap-3">
  <div class="flex flex-wrap items-center gap-2">
    <div class="flex rounded-md border border-line-strong">
      {#each layerOptions as opt, i (opt.v)}
        <button
          onclick={() => pickLayer(opt.v)}
          class={`px-2.5 py-1 text-[12px] ${effective === opt.v ? 'bg-accent text-white' : 'bg-surface text-muted hover:text-ink'} ${i === 0 ? 'rounded-l-md' : 'rounded-r-md'}`}
        >
          {opt.label}
        </button>
      {/each}
    </div>
    <span class="text-[11px] text-faint">
      {effective === 'canvas'
        ? '不请求任何外部瓦片，纯本地绘制'
        : `在线瓦片 · ${tiles.data?.attribution || ''}`}
    </span>
    {#if tiles.data?.frame !== 'gcj02' && effective === 'leaflet'}
      <button
        onclick={openSettings}
        class="text-[11px] text-warn hover:underline"
        title="底图是 GCJ-02 的图源时必须把坐标系切到 GCJ-02，否则点位会整体偏几百米"
      >
        坐标系可能与底图不一致
      </button>
    {/if}
  </div>

  {#if bounds.error}
    <ErrorBox>{bounds.error}</ErrorBox>
  {:else if bounds.loading || !bounds.data}
    <Card class="grid h-[70vh] place-items-center">
      <Spinner label="正在计算视野" />
    </Card>
  {:else if (bounds.data.count ?? 0) === 0}
    <Card>
      <Empty hint="导入带坐标的到访记录后，这里会画出你去过的所有地方。">还没有带坐标的到访</Empty>
    </Card>
  {:else if effective === 'canvas'}
    <CanvasMap bounds={bounds.data} {selected} onSelect={select} />
  {:else if tiles.data}
    <LeafletMap
      bounds={bounds.data}
      tiles={tiles.data}
      {selected}
      onSelect={select}
      onOpenSettings={openSettings}
    />
  {:else}
    <Card class="grid h-[70vh] place-items-center">
      <Spinner label="正在读取底图配置" />
    </Card>
  {/if}
</div>
