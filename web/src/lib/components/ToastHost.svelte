<script lang="ts">
  import { toastStore } from '../toast.svelte';
  import { cx } from '../cx';
</script>

<div role="status" aria-live="polite" class="fixed right-4 bottom-4 z-[60] flex flex-col gap-2">
  {#each toastStore.items as t (t.id)}
    <div
      class={cx(
        'max-w-sm rounded-md border px-3 py-2 text-sm shadow',
        t.kind === 'ok' ? 'border-up/40 bg-surface' : 'border-down/40 bg-surface text-down-ink'
      )}
    >
      {t.text}
    </div>
  {/each}
</div>
