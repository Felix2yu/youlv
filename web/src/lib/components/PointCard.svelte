<script lang="ts">
  import { dur } from '../format';
  import type { MapPoint } from '../types';
  import Badge from './Badge.svelte';
  import Card from './Card.svelte';

  let { p }: { p: MapPoint } = $props();
</script>

<Card>
  <div class="mb-1 flex items-baseline gap-2">
    <span class="min-w-0 flex-1 truncate text-[13px] font-medium">{p.name}</span>
    <Badge tone="accent">{p.n} 次</Badge>
  </div>
  <div class="text-[12px] text-muted">累计 {dur(p.duration_s)}</div>
  <div class="tnum mt-1 text-[11px] text-faint">
    {p.lat.toFixed(5)}, {p.lon.toFixed(5)}
  </div>
</Card>
