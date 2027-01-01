<script lang="ts">
  import { AlertTriangle, CheckCircle2, Info, XCircle } from '@lucide/svelte';
  import type { Snippet } from 'svelte';
  import { cx } from '../cx';

  // 行内横幅：用于页面主体内需要留在屏幕上的语义提示（查询失败、降级说明等）。
  // 与 Toast 的分工：Toast 是操作后的瞬时反馈（4s 自动消失），Banner 是页面状态，
  // 不自动消失。色调与 feixi token 对齐：成功=up、错误=down、警示用内置 amber。
  type BannerTone = 'error' | 'success' | 'warning' | 'info';

  let {
    tone = 'info',
    title = undefined,
    children = undefined,
    className = undefined
  }: {
    tone?: BannerTone;
    title?: string;
    children?: Snippet;
    className?: string;
  } = $props();

  const TONE_CLASS: Record<BannerTone, string> = {
    error: 'border-down/40 bg-down/10 text-down-ink',
    success: 'border-up/40 bg-up/10 text-up-ink',
    warning: 'border-amber-500/40 bg-amber-500/10 text-amber-700 dark:text-amber-400',
    info: 'border-line bg-surface text-ink-soft'
  };

  const TONE_ICON = { error: XCircle, success: CheckCircle2, warning: AlertTriangle, info: Info };
  const Icon = $derived(TONE_ICON[tone]);
</script>

<div
  role={tone === 'error' ? 'alert' : 'status'}
  class={cx(
    'flex items-start gap-2.5 rounded-lg border px-3.5 py-2.5 text-sm',
    TONE_CLASS[tone],
    className
  )}
>
  <Icon size={16} class="mt-0.5 shrink-0" aria-hidden="true" />
  <div class="min-w-0">
    {#if title}
      <p class="font-medium">{title}</p>
    {/if}
    {#if children}
      <div class={cx('leading-6', title ? 'mt-0.5 text-xs opacity-90' : undefined)}>
        {@render children()}
      </div>
    {/if}
  </div>
</div>
