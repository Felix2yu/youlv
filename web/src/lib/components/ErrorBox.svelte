<script lang="ts">
  import type { Snippet } from 'svelte';

  let { children }: { children: Snippet } = $props();
</script>

<div class="rounded-md border border-danger/40 bg-danger-soft px-3 py-2 text-[13px] text-danger">
  {@render children()}
</div>
