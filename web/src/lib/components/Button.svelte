<script lang="ts">
  import type { Snippet } from 'svelte';

  type Variant = 'primary' | 'ghost' | 'danger' | 'plain';

  let {
    variant = 'ghost',
    size = 'md',
    class: cls = '',
    onclick,
    disabled,
    title,
    'aria-label': ariaLabel,
    children
  }: {
    variant?: Variant;
    size?: 'sm' | 'md';
    class?: string;
    onclick?: (e: MouseEvent) => void;
    disabled?: boolean;
    title?: string;
    'aria-label'?: string;
    children: Snippet;
  } = $props();

  const base =
    'inline-flex items-center justify-center gap-1.5 rounded-md border font-medium transition-colors disabled:cursor-not-allowed disabled:opacity-45';
  const sizes = $derived({ sm: 'h-7 px-2 text-[12px]', md: 'h-8 px-3 text-[13px]' }[size]);
  const variants = $derived(
    {
      primary: 'border-transparent bg-accent text-white hover:brightness-110',
      ghost: 'border-line-strong bg-surface text-ink hover:bg-raised',
      danger: 'border-transparent bg-danger text-white hover:brightness-110',
      plain: 'border-transparent bg-transparent text-muted hover:bg-raised hover:text-ink'
    }[variant]
  );
</script>

<button
  class={`${base} ${sizes} ${variants} ${cls}`}
  {onclick}
  {disabled}
  {title}
  aria-label={ariaLabel}
>
  {@render children()}
</button>
