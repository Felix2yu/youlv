<script lang="ts">
  import { api } from '../api';
  import { useAsync } from '../async.svelte';
  import {
    fitBounds,
    project,
    spreadBox,
    toScreen,
    viewBounds,
    type Pt,
    type View
  } from '../project';
  import { SvelteMap } from 'svelte/reactivity';
  import type { BBox, MapPoint } from '../types';
  import Button from './Button.svelte';
  import Card from './Card.svelte';
  import PointCard from './PointCard.svelte';
  import Spinner from './Spinner.svelte';

  let {
    bounds,
    selected,
    onSelect
  }: {
    bounds: BBox;
    selected: MapPoint | null;
    onSelect: (p: MapPoint | null) => void;
  } = $props();

  let wrapEl = $state<HTMLDivElement | null>(null);
  let svgEl = $state<SVGSVGElement | null>(null);
  let size = $state({ w: 800, h: 520 });
  // 顶层语句只跑一次：初始视野按进入时的 bounds 算（原 React 也是 useState 初始化一次），
  // 之后靠「回到全览」与拖拽/滚轮更新。
  // 顶层直读 prop 会触发 state_referenced_locally，包一层函数读取即为初值快照。
  const initBounds = (() => bounds)();
  let view = $state<View>(fitBounds(spreadBox(initBounds), 800, 520));

  // 手势状态刻意用普通变量：它们只在事件处理器里读写，不需要驱动渲染。
  let drag: { x: number; y: number; cx: number; cy: number } | null = null;
  let pinch: { d: number; k: number; cx: number; cy: number } | null = null;
  const pointers = new SvelteMap<number, { x: number; y: number }>();

  $effect(() => {
    const el = wrapEl;
    if (!el) return;
    const ro = new ResizeObserver(() => {
      const r = el.getBoundingClientRect();
      size = { w: Math.max(320, r.width), h: Math.max(320, r.height) };
    });
    ro.observe(el);
    const r = el.getBoundingClientRect();
    size = { w: Math.max(320, r.width), h: Math.max(320, r.height) };
    return () => ro.disconnect();
  });

  // React 的 onWheel 是在根容器上以 passive 方式挂的，里面调 preventDefault
  // 不生效（页面会跟着一起滚，控制台还刷警告）。缩放必须自己挂非被动监听。
  $effect(() => {
    const el = svgEl;
    if (!el) return;
    const h = (e: WheelEvent) => onWheel(e);
    el.addEventListener('wheel', h, { passive: false });
    return () => el.removeEventListener('wheel', h);
  });

  // 视野变化后取一次点位。k 与中心量化到 4 位，避免拖动中每像素都发请求。
  const viewKey = $derived(`${view.cx.toFixed(4)},${view.cy.toFixed(4)},${view.k.toFixed(3)}`);
  const fetched = useAsync(
    () => {
      const b = viewBounds(view, size.w, size.h);
      return api.mapPoints({ west: b.west, south: b.south, east: b.east, north: b.north });
    },
    () => [viewKey, size.w, size.h]
  );
  // $derived 缓存数组引用：`?? []` 每次求值都是新数组会让下游派生白白重算。
  const points = $derived(fetched.data ?? []);
  const maxN = $derived(Math.max(1, ...points.map((p) => p.n)));

  // 标签避让：按到访次数从多到少逐个占位，与已放置标签重叠的放弃。
  // 没有这一步，几十个点挤在一起的城市，标签会叠成一团黑。
  const labelIds = $derived.by(() => {
    const cand = points.filter((p) => view.k > 40 || p.n / maxN > 0.6).sort((a, b) => b.n - a.n);
    const boxes: { x1: number; y1: number; x2: number; y2: number }[] = [];
    // 派生内每次求值新建的临时结构，用普通对象即可，不需要响应式集合。
    const ok: Record<number, true> = {};
    for (const p of cand) {
      const s = toScreen(project(p.lat, p.lon), view, size.w, size.h);
      if (s.x < 0 || s.y < 0 || s.x > size.w || s.y > size.h) continue;
      const r = 3 + Math.sqrt(p.n / maxN) * 11;
      // 文本宽度按全角 11px 估，比 getBBox 便宜且不需要等 DOM 渲染完
      const w = [...p.name].reduce((a, ch) => a + (ch.charCodeAt(0) > 255 ? 11 : 6), 0) + 6;
      const box = { x1: s.x + r, y1: s.y - 8, x2: s.x + r + 3 + w, y2: s.y + 8 };
      if (boxes.some((b) => !(box.x2 < b.x1 || box.x1 > b.x2 || box.y2 < b.y1 || box.y1 > b.y2)))
        continue;
      boxes.push(box);
      ok[p.place_id] = true;
    }
    return ok;
  });

  type Drawn = { p: MapPoint; s: Pt; r: number; on: boolean };
  const drawn = $derived.by((): Drawn[] => {
    const out: Drawn[] = [];
    for (const p of points) {
      const s = toScreen(project(p.lat, p.lon), view, size.w, size.h);
      if (s.x < -40 || s.y < -40 || s.x > size.w + 40 || s.y > size.h + 40) continue;
      out.push({
        p,
        s,
        r: 3 + Math.sqrt(p.n / maxN) * 11,
        on: selected?.place_id === p.place_id
      });
    }
    return out;
  });

  // 经纬网格。档位随缩放切换，否则放大后线会密成一片。
  const graticule = $derived.by(() => {
    const step = view.k > 60 ? 0.01 : view.k > 12 ? 0.05 : view.k > 3 ? 0.25 : 1;
    const lines: { x1: number; y1: number; x2: number; y2: number }[] = [];
    const push = (lat1: number, lon1: number, lat2: number, lon2: number) => {
      const a = toScreen(project(lat1, lon1), view, size.w, size.h);
      const b = toScreen(project(lat2, lon2), view, size.w, size.h);
      lines.push({ x1: a.x, y1: a.y, x2: b.x, y2: b.y });
    };
    for (let lon = -180; lon <= 180; lon += step) push(-85, lon, 85, lon);
    for (let lat = -80; lat <= 80; lat += step) push(lat, -180, lat, 180);
    return lines;
  });

  function reset() {
    view = fitBounds(spreadBox(bounds), size.w, size.h);
  }

  function zoomBy(factor: number) {
    view = { ...view, k: Math.min(4000, Math.max(0.9, view.k * factor)) };
  }

  // 以鼠标为锚：缩放前后，光标下的那个墨卡托点必须落在同一像素上。
  function onWheel(e: WheelEvent) {
    e.preventDefault();
    const r = (e.currentTarget as SVGSVGElement).getBoundingClientRect();
    const mx = e.clientX - r.left;
    const my = e.clientY - r.top;
    const before = {
      x: (mx - size.w / 2) / (view.k * size.w) + view.cx,
      y: (my - size.h / 2) / (view.k * size.w) + view.cy
    };
    const k2 = Math.min(4000, Math.max(0.9, view.k * Math.pow(1.0015, -e.deltaY)));
    const cx2 = before.x - (mx - size.w / 2) / (k2 * size.w);
    const cy2 = before.y - (my - size.h / 2) / (k2 * size.w);
    view = { cx: cx2, cy: cy2, k: k2 };
  }

  function pinchDistance(): number {
    const pts = [...pointers.values()];
    if (pts.length < 2) return 0;
    return Math.hypot(pts[0].x - pts[1].x, pts[0].y - pts[1].y);
  }

  function pointerDown(e: PointerEvent) {
    (e.target as Element).setPointerCapture?.(e.pointerId);
    pointers.set(e.pointerId, { x: e.clientX, y: e.clientY });
    if (pointers.size === 2) {
      // 第二根手指落下：进入捏合，同时放弃单指拖拽，
      // 否则两种手势会在同一次移动里互相打架。
      drag = null;
      pinch = { d: pinchDistance(), k: view.k, cx: view.cx, cy: view.cy };
      return;
    }
    drag = { x: e.clientX, y: e.clientY, cx: view.cx, cy: view.cy };
  }

  function pointerMove(e: PointerEvent) {
    if (pointers.has(e.pointerId)) {
      pointers.set(e.pointerId, { x: e.clientX, y: e.clientY });
    }
    const p = pinch;
    if (p && pointers.size >= 2) {
      const d2 = pinchDistance();
      if (p.d > 0 && d2 > 0) {
        view = {
          cx: p.cx,
          cy: p.cy,
          k: Math.min(4000, Math.max(0.9, p.k * (d2 / p.d)))
        };
      }
      return;
    }
    if (!drag) return;
    const d = drag;
    view = {
      ...view,
      cx: d.cx - (e.clientX - d.x) / (view.k * size.w),
      cy: d.cy - (e.clientY - d.y) / (view.k * size.w)
    };
  }

  function pointerEnd(e: PointerEvent) {
    pointers.delete(e.pointerId);
    if (pointers.size < 2) pinch = null;
    drag = null;
  }
</script>

<div class="flex flex-col gap-2">
  <div class="flex items-center gap-2">
    <Button size="sm" onclick={reset}>回到全览</Button>
    <!-- 键盘与触屏用户也得能缩放：滚轮和捏合之外，留一对显式按钮。 -->
    <Button size="sm" onclick={() => zoomBy(1 / 1.4)} aria-label="缩小">−</Button>
    <Button size="sm" onclick={() => zoomBy(1.4)} aria-label="放大">＋</Button>
    <span class="tnum text-[11px] text-faint">
      {points.length} 个地点 · 缩放
      {view.k < 2 ? '1' : Math.round(view.k).toLocaleString('zh-CN')}×
    </span>
    {#if fetched.loading}<Spinner />{/if}
    {#if fetched.error}<span class="text-[11px] text-danger">{fetched.error}</span>{/if}
  </div>
  <div class="flex gap-2">
    <Card padded={false} class="min-w-0 flex-1 overflow-hidden">
      <div bind:this={wrapEl} class="h-[62vh] min-h-[320px] w-full">
        <!-- 地图画布是指针手势表面（拖拽/捏合/滚轮缩放、点空白取消选择），
             键盘等价操作在上方「回到全览/缩放」按钮里，这里只声明呈现语义。 -->
        <svg
          bind:this={svgEl}
          role="presentation"
          width={size.w}
          height={size.h}
          class="cursor-grab touch-none select-none active:cursor-grabbing"
          onpointerdown={pointerDown}
          onpointermove={pointerMove}
          onpointerup={pointerEnd}
          onpointercancel={pointerEnd}
          onclick={() => onSelect(null)}
        >
          <rect width={size.w} height={size.h} fill="var(--color-surface)"></rect>
          {#each graticule as l, i (i)}
            <line
              x1={l.x1}
              y1={l.y1}
              x2={l.x2}
              y2={l.y2}
              stroke="var(--color-line)"
              stroke-width="1"
            ></line>
          {/each}
          {#each drawn as d (d.p.place_id)}
            <g
              class="cursor-pointer"
              role="button"
              tabindex="0"
              aria-label={d.p.name}
              onclick={(e) => {
                e.stopPropagation();
                onSelect(d.p);
              }}
              onkeydown={(e) => {
                if (e.key !== 'Enter' && e.key !== ' ') return;
                e.preventDefault();
                e.stopPropagation();
                onSelect(d.p);
              }}
            >
              <circle
                cx={d.s.x}
                cy={d.s.y}
                r={d.r}
                fill="var(--color-accent)"
                fill-opacity="0.28"
                stroke={d.on ? 'var(--color-ink)' : 'var(--color-accent)'}
                stroke-width={d.on ? 2 : 1}
              ></circle>
              {#if labelIds[d.p.place_id]}
                <text
                  x={d.s.x + d.r + 3}
                  y={d.s.y + 3.5}
                  font-size="11"
                  fill="var(--color-ink)"
                  class="pointer-events-none"
                >
                  {d.p.name}
                </text>
              {/if}
            </g>
          {/each}
        </svg>
      </div>
    </Card>
    <aside class="hidden w-56 shrink-0 lg:block">
      {#if selected}<PointCard p={selected} />{/if}
    </aside>
  </div>
  {#if selected}
    <div class="lg:hidden">
      <PointCard p={selected} />
    </div>
  {/if}
</div>
