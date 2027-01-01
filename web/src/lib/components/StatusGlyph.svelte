<script lang="ts">
  import { AlertCircle, CheckCircle2, CircleDashed, Clock, PauseCircle } from '@lucide/svelte';
  import { statusMeta } from '../status';
  import type { Display } from '../types';

  let {
    status,
    started,
    size = 16
  }: {
    status: Display;
    started: boolean;
    size?: number;
  } = $props();

  const meta = $derived(statusMeta(status));
  // 运行中（含 started 信号）画三个跳动的点；宕机例外，它有确定的终态图标
  const spinning = $derived((started && status !== 'down') || status === 'started');
</script>

{#if spinning}
  <span
    class="spinner"
    style="color: {meta.color}"
    title={meta.tip}
    role="img"
    aria-label="运行中：{meta.tip}"
  >
    <span></span>
    <span></span>
    <span></span>
  </span>
{:else}
  {#if status === 'up'}
    <CheckCircle2
      {size}
      style="color: {meta.color}"
      title={meta.tip}
      role="img"
      aria-label="{meta.label}：{meta.tip}"
    />
  {:else if status === 'grace'}
    <Clock
      {size}
      style="color: {meta.color}"
      title={meta.tip}
      role="img"
      aria-label="{meta.label}：{meta.tip}"
    />
  {:else if status === 'down'}
    <AlertCircle
      {size}
      style="color: {meta.color}"
      title={meta.tip}
      role="img"
      aria-label="{meta.label}：{meta.tip}"
    />
  {:else if status === 'paused'}
    <PauseCircle
      {size}
      style="color: {meta.color}"
      title={meta.tip}
      role="img"
      aria-label="{meta.label}：{meta.tip}"
    />
  {:else}
    <CircleDashed
      {size}
      style="color: {meta.color}"
      title={meta.tip}
      role="img"
      aria-label="{meta.label}：{meta.tip}"
    />
  {/if}
{/if}
