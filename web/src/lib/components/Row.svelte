<script lang="ts">
  import type { Snippet } from 'svelte';

  let { k, v }: { k: string; v: string | Snippet } = $props();
</script>

<!-- 定义列表式的紧凑键值行。统计页与地点详情都在用。 -->
<div class="flex items-baseline justify-between gap-3 border-b border-line py-1.5 last:border-0">
  <span class="shrink-0 text-[12px] text-muted">{k}</span>
  <span class="tnum text-right text-[13px] text-ink">
    {#if typeof v === 'string'}{v}{:else}{@render v()}{/if}
  </span>
</div>
