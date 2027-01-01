<script lang="ts">
  import {
    Activity,
    ArrowDownCircle,
    ArrowUpCircle,
    BellRing,
    PauseCircle,
    RefreshCw
  } from '@lucide/svelte';
  import { cx } from '../cx';
  import { formatDateTime, humanDuration } from '../time';
  import { pingKindLabel } from '../status';
  import type { StreamEvent } from '../types';
  import EmptyState from './EmptyState.svelte';

  let {
    events,
    loading,
    onRetry,
    retrying
  }: {
    events: StreamEvent[];
    loading: boolean;
    onRetry: (code: string) => void;
    retrying: boolean;
  } = $props();

  // EventStream merges signals, status transitions and alert deliveries into one
  // timeline so an outage reads as a story instead of three unrelated tables.
  function flipText(oldStatus: string, newStatus: string, reason?: 'timeout' | 'fail'): string {
    switch (newStatus) {
      case 'down':
        return reason === 'fail'
          ? '状态转为宕机：收到失败信号'
          : '状态转为宕机：成功信号未按时到达，宽限期已过';
      case 'up':
        return '状态恢复正常';
      case 'paused':
        return '监控已暂停';
      case 'new':
        return oldStatus === 'paused' ? '监控已恢复，等待新的 ping' : '等待第一个 ping';
      default:
        return `状态变为 ${newStatus}`;
    }
  }

  function isAlert(e: StreamEvent): boolean {
    return (
      (e.type === 'ping' && e.kind === 'fail') ||
      (e.type === 'flip' && e.new_status === 'down') ||
      (e.type === 'notification' && !!e.error && e.error !== 'Sending')
    );
  }

  function pingSummary(e: Extract<StreamEvent, { type: 'ping' }>): string {
    const parts = [pingKindLabel(e.kind)];
    if (e.duration) parts.push(`运行 ${humanDuration(e.duration * 1000)}`);
    if (e.exit_status !== undefined) parts.push(`退出码 ${e.exit_status}`);
    if (e.rid) parts.push(`rid ${e.rid}`);
    return `收到信号：${parts.join(' · ')}`;
  }
</script>

<div class="space-y-2 rounded-lg border border-line bg-surface p-4 dark:bg-transparent">
  <h2 class="text-sm font-semibold">事件流</h2>
  {#if loading && events.length === 0}
    <div class="text-xs text-ink-soft">加载中…</div>
  {:else if events.length === 0}
    <EmptyState>还没有事件。</EmptyState>
  {:else}
    <!-- 事件流是只读列表（非交互元素不能带非负 tabindex），滚动用鼠标/触控；键盘翻阅走页面级滚动 -->
    <ul aria-label="事件流列表" class="max-h-96 space-y-1 overflow-auto pr-1">
      {#each events as e, i (i)}
        <li
          class={cx(
            'flex items-start gap-2 border-t border-line py-1 text-xs first:border-t-0',
            isAlert(e) && 'bg-down/5'
          )}
        >
          <span class="mt-0.5 w-32 shrink-0 text-ink-soft">{formatDateTime(e.date)}</span>
          {#if e.type === 'ping'}
            <Activity
              size={14}
              class={cx('mt-0.5 shrink-0', e.kind === 'fail' ? 'text-down-ink' : 'text-ink-soft')}
            />
          {:else if e.type === 'notification'}
            <BellRing
              size={14}
              class={cx(
                'mt-0.5 shrink-0',
                e.error
                  ? 'text-down-ink'
                  : e.status === 'stable'
                    ? 'text-up-ink'
                    : e.status === 'flap'
                      ? 'text-late-ink'
                      : 'text-ink-soft'
              )}
            />
          {:else if e.new_status === 'down'}
            <ArrowDownCircle size={14} class="mt-0.5 shrink-0 text-down-ink" />
          {:else if e.new_status === 'up'}
            <ArrowUpCircle size={14} class="mt-0.5 shrink-0 text-up-ink" />
          {:else}
            <PauseCircle size={14} class="mt-0.5 shrink-0 text-ink-soft" />
          {/if}
          <span class="min-w-0 flex-1">
            {#if e.type === 'ping'}
              <span class={cx(e.kind === 'fail' && 'font-medium text-down-ink')}>
                {pingSummary(e)}
              </span>
            {:else if e.type === 'flip'}
              <span class={cx(e.new_status === 'down' && 'font-medium text-down-ink')}>
                {flipText(e.old_status, e.new_status, e.reason)}
              </span>
            {:else if e.error === ''}
              {#if e.status === 'down'}
                已通过「{e.channel || '已删除渠道'}」发送宕机告警
              {:else if e.status === 'flap'}
                已通过「{e.channel || '已删除渠道'}」发送抖动告警（已合并逐条通知）
              {:else if e.status === 'stable'}
                已通过「{e.channel || '已删除渠道'}」发送抖动结束通知
              {:else}
                已通过「{e.channel || '已删除渠道'}」发送恢复通知
              {/if}
            {:else if e.error === 'Sending'}
              <span class="text-ink-soft">正在向「{e.channel || '已删除渠道'}」投递…</span>
            {:else}
              <span class="text-down-ink">
                向「{e.channel || '已删除渠道'}」发送失败：{e.error}
              </span>
            {/if}
          </span>
          {#if e.type === 'notification' && e.error}
            <button
              class="inline-flex shrink-0 items-center gap-1 rounded border border-line px-1.5 py-0.5 text-ink-soft hover:text-ink disabled:opacity-50"
              disabled={retrying}
              title={e.error === 'Sending' ? '正在投递中' : e.error}
              onclick={() => onRetry(e.code)}
            >
              <RefreshCw size={11} /> 重发
            </button>
          {/if}
        </li>
      {/each}
    </ul>
  {/if}
</div>
