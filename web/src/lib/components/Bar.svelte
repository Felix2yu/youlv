<script lang="ts">
  let {
    value,
    max,
    color,
    height = 6
  }: { value: number; max: number; color?: string; height?: number } = $props();

  // 横向条形：统计页的主力图形。n 为 0 时不画，避免出现 1px 的残条。
  const pct = $derived(max > 0 ? Math.max(value > 0 ? 2 : 0, (value / max) * 100) : 0);
</script>

<div class="w-full overflow-hidden rounded-full bg-raised" style={`height: ${height}px`}>
  <div
    class="h-full rounded-full transition-[width] duration-300"
    style={`width: ${pct}%; background-color: ${color ?? 'var(--color-accent)'}`}
  ></div>
</div>
