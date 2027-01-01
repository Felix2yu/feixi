<script lang="ts">
  import type { Snippet } from 'svelte';
  import { cx } from '../cx';

  type Variant = 'primary' | 'ghost' | 'danger' | 'outline';

  let {
    children,
    onclick,
    variant = 'outline',
    size = 'md',
    disabled = false,
    title = undefined,
    type = 'button',
    className = '',
    ariaLabel = undefined,
    ref = $bindable(null)
  }: {
    children: Snippet;
    onclick?: () => void;
    variant?: Variant;
    size?: 'sm' | 'md';
    disabled?: boolean;
    title?: string;
    type?: 'button' | 'submit';
    className?: string;
    ariaLabel?: string;
    /** 确认框要把初始焦点送到「取消 / 确认」按钮上，宿主用 bind:ref 接元素 */
    ref?: HTMLButtonElement | null;
  } = $props();

  const base =
    'inline-flex items-center gap-1.5 rounded-md border font-medium transition disabled:opacity-50 disabled:cursor-not-allowed whitespace-nowrap';
  const sizes = $derived(size === 'sm' ? 'px-2 py-1 text-xs' : 'px-3 py-1.5 text-sm');
  const variants = $derived(
    {
      primary: 'bg-accent text-accent-ink border-accent hover:opacity-90',
      outline: 'bg-surface border-line text-ink hover:bg-canvas dark:bg-transparent',
      ghost: 'border-transparent bg-transparent text-ink-soft hover:text-ink',
      danger: 'border-down/40 text-down-ink hover:bg-down/10'
    }[variant]
  );
</script>

<button
  bind:this={ref}
  {type}
  {title}
  aria-label={ariaLabel}
  {disabled}
  {onclick}
  class={cx(base, sizes, variants, className)}
>
  {@render children()}
</button>
