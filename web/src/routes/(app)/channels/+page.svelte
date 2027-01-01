<script lang="ts">
  import { Mail, Plus, Send, Trash2 } from '@lucide/svelte';
  import { onMount } from 'svelte';
  import Button from '../../../lib/components/Button.svelte';
  import Card from '../../../lib/components/Card.svelte';
  import ChannelForm from '../../../lib/components/ChannelForm.svelte';
  import EmptyState from '../../../lib/components/EmptyState.svelte';
  import { api } from '../../../lib/api';
  import { cx } from '../../../lib/cx';
  import { confirm } from '../../../lib/confirm.svelte';
  import { createQuery, invalidateQuery } from '../../../lib/query.svelte';
  import { formatDateTime, humanDuration } from '../../../lib/time';
  import { message, toast } from '../../../lib/toast.svelte';
  import type { Channel } from '../../../lib/types';

  const list = createQuery('channels', api.channels);
  const meta = createQuery('meta', api.meta);
  let editing = $state<Channel | null>(null);
  let creating = $state(false);
  let testing = $state(false);

  onMount(() => () => {
    list.detach();
    meta.detach();
  });

  const channels = $derived(list.data?.channels ?? []);
  const disabled = $derived(channels.filter((c) => c.disabled));
  const schemas = $derived(meta.data?.apprise_schemas ?? []);
  const nagPeriod = $derived(meta.data?.nag_period_seconds ?? 0);

  function reload(): void {
    invalidateQuery('channels');
    invalidateQuery('checks');
  }

  async function test(code: string): Promise<void> {
    testing = true;
    try {
      await api.testChannel(code);
      toast('测试消息已发出');
    } catch (e) {
      toast(`发送失败：${message(e)}`, 'error');
    } finally {
      testing = false;
    }
  }

  async function toggle(ch: Channel): Promise<void> {
    try {
      await api.updateChannel(ch.code, { disabled: !ch.disabled });
      reload();
    } catch {
      // 原版这个 mutation 没挂 onError：失败静默，卡片状态不变
    }
  }

  async function remove(code: string): Promise<void> {
    try {
      await api.deleteChannel(code);
      reload();
      toast('渠道已删除');
    } catch (e) {
      toast(message(e), 'error');
    }
  }

  // mask hides credentials in the URL list.
  function mask(u: string): string {
    const i = u.indexOf('://');
    if (i < 0) return u;
    const rest = u.slice(i + 3);
    const at = rest.indexOf('@');
    if (at < 0) return u;
    const host = rest.slice(at + 1);
    const scheme = u.slice(0, i);
    const user = rest.slice(0, at).split(':')[0];
    return `${scheme}://${user}:***@${host}`;
  }
</script>

<div class="space-y-4">
  <div class="flex items-center justify-between">
    <h1 class="text-base font-semibold">通知渠道</h1>
    <Button variant="primary" onclick={() => (creating = true)}>
      <Plus size={16} /> 新建渠道
    </Button>
  </div>

  {#if disabled.length > 0}
    <div class="rounded-md border border-late/40 bg-late/10 px-3 py-2 text-xs">
      {disabled.length} 个渠道因连续失败被停用，修好 URL 后在卡片上重新启用。
    </div>
  {/if}

  {#if channels.length === 0}
    <EmptyState>
      还没有渠道。apprise 支持 200+
      服务：Telegram、Slack、Discord、企业微信、ntfy、邮件（mailto）等都写在一个 URL 里。
    </EmptyState>
  {:else}
    <div class="grid gap-3 md:grid-cols-2">
      {#each channels as ch (ch.code)}
        <Card className={cx('space-y-2', ch.disabled && 'opacity-70')}>
          <div class="flex items-center gap-2">
            <Mail size={15} class="text-ink-soft" />
            <span class="min-w-0 flex-1 truncate font-medium">{ch.name}</span>
            {#if ch.disabled}
              <span class="rounded bg-down/10 px-1.5 py-0.5 text-[11px] text-down-ink">
                已停用
              </span>
            {/if}
          </div>
          <ul class="space-y-0.5">
            {#each ch.urls as u (u)}
              <li class="truncate font-mono text-[11px] text-ink-soft" title={u}>{mask(u)}</li>
            {/each}
          </ul>
          <div class="flex flex-wrap items-center gap-2 text-[11px] text-ink-soft">
            <span>{ch.up ? '宕机+恢复' : '仅宕机'}</span>
            {#if ch.nag && nagPeriod > 0}
              <span class="text-late-ink">每 {humanDuration(nagPeriod * 1000)} 催促</span>
            {/if}
            {#if ch.last_notify}
              <span>最后发送 {formatDateTime(ch.last_notify)}</span>
            {/if}
            {#if ch.last_notify_duration}
              <span>耗时 {humanDuration(ch.last_notify_duration * 1000)}</span>
            {/if}
          </div>
          {#if ch.last_error}
            <div class="truncate text-[11px] text-down-ink" title={ch.last_error}>
              {ch.last_error}
            </div>
          {/if}
          <div class="flex items-center gap-1">
            <Button size="sm" onclick={() => test(ch.code)} disabled={testing}>
              <Send size={13} /> 发送测试
            </Button>
            <Button size="sm" variant="ghost" onclick={() => (editing = ch)}>编辑</Button>
            <Button size="sm" variant="ghost" onclick={() => toggle(ch)}>
              {ch.disabled ? '启用' : '停用'}
            </Button>
            <Button
              size="sm"
              variant="ghost"
              ariaLabel={`删除渠道 ${ch.name}`}
              onclick={async () => {
                const ok = await confirm({
                  title: `删除渠道“${ch.name}”？`,
                  description: '使用该渠道的历史通知记录会保留，但后续检查项无法再向它发送。',
                  confirmLabel: '删除',
                  danger: true
                });
                if (ok) remove(ch.code);
              }}
            >
              <Trash2 size={13} class="text-down-ink" />
            </Button>
          </div>
        </Card>
      {/each}
    </div>
  {/if}

  <ChannelForm
    open={creating || !!editing}
    channel={editing}
    {schemas}
    {nagPeriod}
    onClose={() => {
      creating = false;
      editing = null;
    }}
    onSaved={() => {
      reload();
      creating = false;
      editing = null;
    }}
  />
</div>
