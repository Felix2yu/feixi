<script lang="ts">
  import type { Snippet } from 'svelte';
  import { cx } from '../cx';

  let { children, className = '' }: { children: Snippet; className?: string } = $props();
</script>

<div class={cx('rounded-lg border border-line bg-surface p-4 dark:bg-transparent', className)}>
  {@render children()}
</div>
