<script lang="ts">
  import { cx } from '../cx';

  let {
    value = $bindable(''),
    oninput = undefined,
    rows = undefined,
    placeholder = undefined,
    ariaLabel = undefined,
    className = '',
    id = undefined
  }: {
    value?: string;
    oninput?: (e: { currentTarget: HTMLTextAreaElement }) => void;
    rows?: number;
    placeholder?: string;
    ariaLabel?: string;
    className?: string;
    id?: string;
  } = $props();

  const inputClass =
    'w-full rounded-md border border-line bg-surface px-2.5 py-1.5 text-sm outline-none focus:border-ink-soft dark:bg-transparent';
</script>

<textarea
  bind:value
  {oninput}
  {rows}
  {placeholder}
  aria-label={ariaLabel}
  {id}
  class={cx(inputClass, 'font-mono text-xs', className)}></textarea>
