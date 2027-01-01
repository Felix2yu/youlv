<script lang="ts">
  let { color, class: cls = '' }: { color: string; class?: string } = $props();
</script>

<!-- 活动色点。后端给的是 hex，直接当背景色用。 -->
<span
  class={`inline-block size-2 shrink-0 rounded-full ${cls}`}
  style={`background-color: ${color || 'var(--color-faint)'}`}
></span>
