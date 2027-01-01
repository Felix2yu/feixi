<script lang="ts">
  import type { Snippet } from 'svelte';
  import { cx } from '../cx';

  let {
    value = $bindable(''),
    onchange = undefined,
    ariaLabel = undefined,
    className = '',
    children
  }: {
    value?: string;
    onchange?: (e: { currentTarget: HTMLSelectElement }) => void;
    ariaLabel?: string;
    className?: string;
    children: Snippet;
  } = $props();

  const inputClass =
    'w-full rounded-md border border-line bg-surface px-2.5 py-1.5 text-sm outline-none focus:border-ink-soft dark:bg-transparent';
</script>

<select bind:value {onchange} aria-label={ariaLabel} class={cx(inputClass, 'w-auto', className)}>
  {@render children()}
</select>
