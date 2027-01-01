<script lang="ts">
  import { cx } from '../cx';

  let {
    value = $bindable(''),
    oninput = undefined,
    type = undefined,
    placeholder = undefined,
    ariaLabel = undefined,
    className = '',
    disabled = false,
    min = undefined,
    max = undefined,
    step = undefined,
    id = undefined
  }: {
    value?: string | number;
    oninput?: (e: { currentTarget: HTMLInputElement }) => void;
    type?: string;
    placeholder?: string;
    ariaLabel?: string;
    className?: string;
    disabled?: boolean;
    min?: number | string;
    max?: number | string;
    step?: number | string;
    id?: string;
  } = $props();

  const inputClass =
    'w-full rounded-md border border-line bg-surface px-2.5 py-1.5 text-sm outline-none focus:border-ink-soft dark:bg-transparent';
</script>

<input
  {type}
  bind:value
  {oninput}
  {placeholder}
  aria-label={ariaLabel}
  {disabled}
  {min}
  {max}
  {step}
  {id}
  class={cx(inputClass, className)}
/>
