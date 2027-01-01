<script lang="ts">
  import type { Snippet } from 'svelte';

  let { children, aside }: { children: Snippet; aside?: string | Snippet } = $props();
</script>

<div class="mb-2 flex items-baseline justify-between gap-3">
  <h2 class="text-[13px] font-semibold tracking-wide text-ink">{@render children()}</h2>
  {#if aside}
    <div class="text-[12px] text-faint">
      {#if typeof aside === 'string'}{aside}{:else}{@render aside()}{/if}
    </div>
  {/if}
</div>
