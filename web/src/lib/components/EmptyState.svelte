<script lang="ts">
  import type { Snippet } from 'svelte';

  let { children }: { children: Snippet } = $props();
</script>

<div
  class="rounded-lg border border-dashed border-line px-4 py-10 text-center text-sm text-ink-soft"
>
  {@render children()}
</div>
