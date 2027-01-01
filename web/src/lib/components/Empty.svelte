<script lang="ts">
  import type { Snippet } from 'svelte';

  let { children, hint }: { children: Snippet; hint?: string } = $props();
</script>

<div class="flex flex-col items-center gap-1 py-10 text-center">
  <div class="text-[13px] text-muted">{@render children()}</div>
  {#if hint}<div class="max-w-sm text-[12px] leading-relaxed text-faint">{hint}</div>{/if}
</div>
