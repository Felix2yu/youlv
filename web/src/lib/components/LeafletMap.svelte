<script lang="ts">
  import { api } from '../api';
  import { dur } from '../format';
  import { spreadBox } from '../project';
  import type { BBox, MapPoint, TilesConfig } from '../types';
  import Button from './Button.svelte';
  import Card from './Card.svelte';
  import ErrorBox from './ErrorBox.svelte';
  import PointCard from './PointCard.svelte';
  import Spinner from './Spinner.svelte';

  let {
    bounds,
    tiles,
    selected,
    onSelect,
    onOpenSettings
  }: {
    bounds: BBox;
    tiles: TilesConfig;
    selected: MapPoint | null;
    onSelect: (p: MapPoint | null) => void;
    onOpenSettings: () => void;
  } = $props();

  let mapEl = $state<HTMLDivElement | null>(null);
  let err = $state<string | null>(null);
  let ready = $state(false);
  // 瓦片 404 / 连不通时 Leaflet 不会抛错，只是留一片空白。
  // 必须自己数失败次数，否则用户看到的永远是「地图没反应」。
  let tileFail = $state(0);

  $effect(() => {
    // 底图配置变了必须重建地图：否则在设置里换了图源、回到这里还是旧图，
    // 用户只能刷新页面才生效。这些读取放在 effect 顶部（同步段），
    // 才会成为重建的依赖；异步段里的读取不参与追踪。
    const urlTemplate = tiles.url_template;
    const subdomains = tiles.subdomains;
    const maxZoom = tiles.max_zoom;
    const attribution = tiles.attribution;
    const frame = tiles.frame;
    const south = bounds.south;
    const west = bounds.west;
    const north = bounds.north;
    const east = bounds.east;

    const el = mapEl;
    if (!el) return;
    let map: import('leaflet').Map | null = null;
    let cancelled = false;
    err = null;
    ready = false;
    tileFail = 0;

    void (async () => {
      try {
        const L = await import('leaflet');
        await import('leaflet/dist/leaflet.css');
        if (cancelled) return;
        map = L.map(el, { zoomControl: true, attributionControl: true });
        // 瓦片地址与子域都来自服务端设置：自托管用户可以指向自己的瓦片
        // 服务器（离线、内网、自建），不必改前端代码。
        const layer = L.tileLayer(urlTemplate, {
          subdomains: subdomains
            .split(',')
            .map((s) => s.trim())
            .filter(Boolean),
          maxZoom,
          attribution
        });
        layer.on('tileerror', () => {
          tileFail = tileFail + 1;
        });
        layer.addTo(map);
        const box = spreadBox({ south, west, north, east });
        map.fitBounds(L.latLngBounds([box.south, box.west], [box.north, box.east]), {
          padding: [24, 24]
        });
        // 图层组只建一次：以前每次 load() 都新建一个 addTo(map)，旧的从不移除，
        // 于是平移缩放几次后标记层层叠加。同时用它挡住慢响应的乱序覆盖。
        const g = L.layerGroup().addTo(map);
        let seq = 0;
        const load = async () => {
          if (!map) return;
          const b = map.getBounds();
          const mine = ++seq;
          const list = await api.mapPoints(
            {
              west: b.getWest(),
              south: b.getSouth(),
              east: b.getEast(),
              north: b.getNorth()
            },
            frame === 'gcj02' ? 'gcj02' : 'wgs84'
          );
          // 过期响应（期间又移动过）直接丢弃，否则先发后到会盖掉新的视野。
          if (cancelled || mine !== seq) return;
          g.clearLayers();
          const maxN = Math.max(1, ...list.map((p) => p.n));
          // 底图是 GCJ-02 的（高德/腾讯/国内图源）时，点位必须也用 GCJ-02，
          // 否则整体偏移三四百米。国内底图与 WGS-84 混用是这个应用最容易
          // 踩的坑，所以坐标系由设置决定而不是在前端写死。
          const useGCJ = frame === 'gcj02';
          for (const p of list) {
            const r = 4 + Math.sqrt(p.n / maxN) * 12;
            const lat = useGCJ ? p.lat_gcj : p.lat;
            const lon = useGCJ ? p.lon_gcj : p.lon;
            L.circleMarker([lat, lon], {
              radius: r,
              color: '#2f6b4f',
              weight: 1,
              fillColor: '#2f6b4f',
              fillOpacity: 0.3
            })
              .bindTooltip(`${p.name} · ${p.n} 次 · ${dur(p.duration_s)}`)
              .on('click', () => onSelect(p))
              .addTo(g);
          }
        };
        map.on('moveend', () => void load());
        await load();
        ready = true;
      } catch (e) {
        if (!cancelled) err = e instanceof Error ? e.message : String(e);
      }
    })();

    return () => {
      cancelled = true;
      map?.remove();
    };
  });

  /** 从 URL 模板里抠出主机名，用来在报错里说清「是哪个源连不上」。 */
  function hostOf(tpl: string): string {
    try {
      return new URL(tpl.replace('{s}', '1')).host;
    } catch {
      return tpl.slice(0, 40);
    }
  }
</script>

<div class="flex flex-col gap-2">
  {#if tileFail >= 4}
    <div
      class="flex flex-wrap items-center gap-2 rounded-md border border-warn/40 bg-warn-soft px-3 py-2 text-[12px] text-warn"
    >
      <span class="min-w-0 flex-1">
        底图瓦片一直加载不出来：当前网络多半访问不到这个图源（{hostOf(tiles.url_template)}）。
        可以换一个瓦片源，或者切到「自绘」层先看点位。
      </span>
      <Button size="sm" variant="ghost" onclick={onOpenSettings}>去设置换图源</Button>
    </div>
  {/if}
  <div class="flex gap-2">
    <Card padded={false} class="min-w-0 flex-1 overflow-hidden">
      {#if err}
        <div class="p-3">
          <ErrorBox>底图加载失败：{err}</ErrorBox>
        </div>
      {:else if !ready}
        <div class="grid h-[62vh] min-h-[320px] place-items-center">
          <Spinner label="正在加载底图" />
        </div>
      {/if}
      <div bind:this={mapEl} class="h-[62vh] min-h-[320px] w-full"></div>
    </Card>
    <aside class="hidden w-56 shrink-0 lg:block">
      {#if selected}<PointCard p={selected} />{/if}
    </aside>
  </div>
</div>
