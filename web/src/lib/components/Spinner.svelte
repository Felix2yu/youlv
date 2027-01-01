<script lang="ts">
  let { label = '加载中' }: { label?: string } = $props();
</script>

<div class="flex items-center gap-2 text-[13px] text-muted">
  <span class="size-3.5 animate-spin rounded-full border-2 border-line-strong border-t-accent"
  ></span>
  {label}
</div>
