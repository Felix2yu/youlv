<script lang="ts">
  import type { Snippet } from 'svelte';

  let {
    children,
    tone = 'neutral',
    title
  }: {
    children: Snippet;
    tone?: 'neutral' | 'accent' | 'warn' | 'danger' | 'info';
    title?: string;
  } = $props();

  const tones = $derived(
    {
      neutral: 'border-line-strong bg-raised text-muted',
      accent: 'border-accent-line bg-accent-soft text-accent',
      warn: 'border-warn/40 bg-warn-soft text-warn',
      danger: 'border-danger/40 bg-danger-soft text-danger',
      info: 'border-info/40 bg-info-soft text-info'
    }[tone]
  );
</script>

<span
  {title}
  class={`inline-flex shrink-0 items-center rounded border px-1.5 py-px text-[11px] leading-[16px] ${tones}`}
>
  {@render children()}
</span>
