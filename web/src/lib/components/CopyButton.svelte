<script lang="ts">
  import { Check, Copy } from '@lucide/svelte';
  import { toast } from '../toast.svelte';
  import Button from './Button.svelte';

  let { value, label = undefined }: { value: string; label?: string } = $props();
  let copied = $state(false);

  async function copy(): Promise<void> {
    try {
      await navigator.clipboard.writeText(value);
    } catch {
      // Clipboard needs a secure context; fall back to selecting the text.
      toast('无法访问剪贴板，已选中文字', 'error');
      const el = document.getElementById(`copy-${label ?? value}`) as HTMLInputElement | null;
      el?.select();
      return;
    }
    copied = true;
    setTimeout(() => (copied = false), 1200);
  }
</script>

<Button size="sm" variant="ghost" onclick={copy} title="复制到剪贴板">
  <span aria-hidden="true">
    {#if copied}
      <Check size={14} class="text-up-ink" />
    {:else}
      <Copy size={14} />
    {/if}
  </span>
  {#if label}
    <span>{label}</span>
  {:else}
    <span class="sr-only">复制到剪贴板</span>
  {/if}
  <span class="sr-only" aria-live="polite">{copied ? '已复制' : ''}</span>
</Button>
