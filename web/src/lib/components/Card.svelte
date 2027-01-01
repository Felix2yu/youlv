<script lang="ts">
  import type { Snippet } from 'svelte';

  let {
    children,
    class: cls = '',
    padded = true
  }: {
    children: Snippet;
    class?: string;
    padded?: boolean;
  } = $props();
</script>

<!-- 一组够用的原语。不引组件库的原因很实际：这六个页面总共只需要卡片、
     按钮、标签三种容器，引 MUI 之类的代价是几百 KB 与一套主题系统。 -->
<div
  class={`rounded-[var(--radius-card)] border border-line bg-surface ${padded ? 'p-3' : ''} ${cls}`}
>
  {@render children()}
</div>
