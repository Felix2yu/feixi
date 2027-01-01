<script lang="ts">
  import type { Snippet } from 'svelte';

  let {
    label,
    hint = undefined,
    children
  }: { label: string; hint?: string; children: Snippet } = $props();

  // FieldGroup 用于一组按钮 + 输入框：不能让 <label> 包住多个控件，
  // 否则点标题会误触第一个预设按钮。
  // Svelte 5 没有 useId：组件脚本按实例执行，随机后缀即可保证 id 不撞车
  const id = `feixi-group-${Math.random().toString(36).slice(2, 10)}`;
</script>

<div role="group" aria-labelledby={id}>
  <span {id} class="mb-1 block text-xs font-medium text-ink-soft">{label}</span>
  {@render children()}
  {#if hint}
    <span class="mt-1 block text-xs text-ink-soft">{hint}</span>
  {/if}
</div>
