<script lang="ts" module>
  // 每个实例一个 mask id：侧栏与移动端顶栏各渲染一次，id 撞了 mask 就会互相覆盖。
  let maskSeq = 0;

  function nextMaskId(): string {
    maskSeq += 1;
    return `brand-mask-${maskSeq}`;
  }
</script>

<script lang="ts">
  let { class: cls = '' }: { class?: string } = $props();
  const maskId = nextMaskId();
</script>

<!-- 品牌折叠地图（与 web/icon-src/ 的应用图标同一图形），侧栏与移动端顶栏共用。
     走 mask 镂空：折痕、旅程、定位针处透出 span 的主题色底，明暗主题都成立。 -->
<svg viewBox="0 0 24 24" class={cls} aria-hidden="true">
  <mask id={maskId}>
    <g transform="translate(-4.38,-3.36) scale(0.06)">
      <path
        d="M108,152 L218,120 L328,152 L438,120 L438,360 L328,392 L218,360 L108,392 Z"
        fill="#fff"
      />
      <path d="M218,120 L218,360 M328,152 L328,392" stroke="#000" stroke-width="16" fill="none" />
      <path
        d="M158,346 C190,300 178,268 240,250 C296,234 330,232 372,210"
        fill="none"
        stroke="#000"
        stroke-width="15"
        stroke-linecap="round"
        stroke-dasharray="0.1 26"
      />
      <path
        d="M372,150 c-17,0 -30,13 -30,30 c0,22 30,48 30,48 c0,0 30,-26 30,-48 c0,-17 -13,-30 -30,-30 Z"
        fill="#000"
      />
      <circle cx="372" cy="179" r="12" fill="#fff" />
    </g>
  </mask>
  <rect width="24" height="24" fill="currentColor" mask={`url(#${maskId})`} />
</svg>
