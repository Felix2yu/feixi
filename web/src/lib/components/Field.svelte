<script lang="ts">
  import type { Snippet } from 'svelte';

  let {
    label,
    hint = undefined,
    children
  }: { label: string; hint?: string; children: Snippet } = $props();
</script>

<label class="block">
  <span class="mb-1 block text-xs font-medium text-ink-soft">{label}</span>
  {@render children()}
  {#if hint}
    <span class="mt-1 block text-xs text-ink-soft">{hint}</span>
  {/if}
</label>
