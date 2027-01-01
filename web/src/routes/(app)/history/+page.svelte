<script lang="ts">
  import { RefreshCw } from '@lucide/svelte';
  import { onMount } from 'svelte';
  import EmptyState from '../../../lib/components/EmptyState.svelte';
  import { api } from '../../../lib/api';
  import { cx } from '../../../lib/cx';
  import { createQuery, invalidateQuery } from '../../../lib/query.svelte';
  import { formatDateTime } from '../../../lib/time';
  import { message, toast } from '../../../lib/toast.svelte';

  const rows = createQuery('notifications', api.notifications, { interval: () => 10_000 });
  let retrying = $state(false);

  onMount(() => () => rows.detach());

  const list = $derived(rows.data?.notifications ?? []);

  async function retry(code: string): Promise<void> {
    retrying = true;
    try {
      await api.retryNotification(code);
      invalidateQuery('notifications');
      toast('已重新发送');
    } catch (e) {
      toast(message(e), 'error');
    } finally {
      retrying = false;
    }
  }

  function statusLabel(status: string): string {
    switch (status) {
      case 'down':
        return '宕机';
      case 'flap':
        return '抖动';
      case 'stable':
        return '已稳定';
      default:
        return '正常';
    }
  }
</script>

{#if rows.isLoading}
  <div class="text-sm text-ink-soft">加载中…</div>
{:else}
  <div class="space-y-3">
    <div>
      <h1 class="text-base font-semibold">通知历史</h1>
      <p class="mt-1 text-xs text-ink-soft">
        最近 {list.length} 条投递记录；空的“结果”表示发送成功。
      </p>
    </div>

    {#if list.length === 0}
      <EmptyState>还没有发出过通知。</EmptyState>
    {:else}
      <div class="overflow-hidden rounded-lg border border-line bg-surface dark:bg-transparent">
        <table class="w-full text-xs">
          <caption class="sr-only">通知投递记录</caption>
          <thead class="border-b border-line text-left text-ink-soft">
            <tr>
              <th scope="col" class="px-3 py-2 font-medium">时间</th>
              <th scope="col" class="px-3 py-2 font-medium">检查项</th>
              <th scope="col" class="px-3 py-2 font-medium">渠道</th>
              <th scope="col" class="px-3 py-2 font-medium">状态</th>
              <th scope="col" class="px-3 py-2 font-medium">结果</th>
              <th scope="col" class="px-3 py-2">
                <span class="sr-only">操作</span>
              </th>
            </tr>
          </thead>
          <tbody>
            {#each list as n (n.code)}
              <tr class="border-b border-line last:border-b-0">
                <td class="px-3 py-1.5 whitespace-nowrap">{formatDateTime(n.created)}</td>
                <td class="px-3 py-1.5">{n.check_name || '测试发送'}</td>
                <td class="px-3 py-1.5">{n.channel_name}</td>
                <td
                  class={cx(
                    'px-3 py-1.5',
                    n.status === 'down'
                      ? 'text-down-ink'
                      : n.status === 'flap'
                        ? 'text-late-ink'
                        : 'text-up-ink'
                  )}
                >
                  {statusLabel(n.status)}
                </td>
                <td class="max-w-64 truncate px-3 py-1.5 text-ink-soft" title={n.error}>
                  {#if n.error === 'Sending'}
                    <span class="text-late-ink">投递中…</span>
                  {:else}
                    {n.error || '已发送'}
                  {/if}
                </td>
                <td class="px-3 py-1.5 text-right">
                  {#if n.error && n.error !== 'Sending'}
                    <button
                      type="button"
                      aria-label="重发通知 {n.channel_name}"
                      class="inline-flex items-center gap-1 rounded border border-line px-1.5 py-0.5 text-ink-soft hover:text-ink disabled:opacity-50"
                      disabled={retrying}
                      onclick={() => retry(n.code)}
                    >
                      <RefreshCw size={11} /> 重发
                    </button>
                  {/if}
                </td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    {/if}
  </div>
{/if}
