<script lang="ts">
  import { cx } from '../cx';

  let {
    checked,
    onchange,
    label
  }: {
    checked: boolean;
    onchange: (next: boolean) => void;
    label: string;
  } = $props();
</script>

<button
  type="button"
  role="switch"
  aria-checked={checked}
  onclick={() => onchange(!checked)}
  class="flex w-fit items-center gap-2 text-sm"
>
  <span
    class={cx(
      'relative h-5 w-9 rounded-full border transition',
      checked ? 'border-up/60 bg-up/25' : 'border-line bg-canvas'
    )}
  >
    <span
      class={cx(
        'absolute top-0.5 h-4 w-4 rounded-full bg-surface shadow transition-all',
        checked ? 'left-4.5' : 'left-0.5'
      )}
    ></span>
  </span>
  <span class="text-ink-soft">{label}</span>
</button>
