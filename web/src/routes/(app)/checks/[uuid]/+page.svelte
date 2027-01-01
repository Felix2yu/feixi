<script lang="ts">
  import { goto } from '$app/navigation';
  import { resolve } from '$app/paths';
  import { page } from '$app/state';
  import { ArrowLeft, Eraser, Pause, Pencil, Play, Trash2 } from '@lucide/svelte';
  import { onMount } from 'svelte';
  import Button from '../../../../lib/components/Button.svelte';
  import CopyButton from '../../../../lib/components/CopyButton.svelte';
  import EmptyState from '../../../../lib/components/EmptyState.svelte';
  import EventStream from '../../../../lib/components/EventStream.svelte';
  import PingBodyRow from '../../../../lib/components/PingBodyRow.svelte';
  import StatusGlyph from '../../../../lib/components/StatusGlyph.svelte';
  import Timeline from '../../../../lib/components/Timeline.svelte';
  import { api } from '../../../../lib/api';
  import { cx } from '../../../../lib/cx';
  import { confirm } from '../../../../lib/confirm.svelte';
  import { createQuery, invalidateQuery } from '../../../../lib/query.svelte';
  import { pingKindLabel, statusMeta } from '../../../../lib/status';
  import { statusFeed } from '../../../../lib/statusFeed.svelte';
  import { adaptiveWindow, observedPeriod, windowLabel } from '../../../../lib/timeline';
  import { formatDateTime, fromNow, humanDuration } from '../../../../lib/time';
  import { message, toast } from '../../../../lib/toast.svelte';

  const uuid = $derived(page.params.uuid ?? '');
  const localZone = Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC';

  // 地址后缀就是信号本身，所以直接列出可复制的完整地址，比写 &lt;exitstatus&gt; 这种占位符清楚。
  const SIGNALS: Array<{ suffix: string; meaning: string }> = [
    { suffix: '/success', meaning: '成功：任务按时跑完' },
    { suffix: '/start', meaning: '开始运行，配合 ?rid= 可算出运行时长' },
    { suffix: '/log', meaning: '记一条日志，不改变状态' },
    { suffix: '/fail', meaning: '失败' },
    { suffix: '/2', meaning: '失败并记下退出码 2；脚本里写 /$? 接真实退出码，非 0 都算失败' }
  ];

  const check = createQuery(`check:${page.params.uuid ?? ''}`, () => api.check(uuid));
  const pings = createQuery(`pings:${page.params.uuid ?? ''}`, () => api.pings(uuid));
  // 窗口跟着探测节奏走：每天一次的任务看 30 天，5 分钟一次的任务仍是 24 小时。
  const period = $derived(
    observedPeriod(pings.data?.pings ?? []) ??
      (check.data?.timeout ? check.data.timeout * 1000 : null)
  );
  const windowMs = $derived(adaptiveWindow(period));
  const flips = createQuery(`flips:${page.params.uuid ?? ''}`, () =>
    api.flips(uuid, Math.round(windowMs / 1000))
  );
  const downtimes = createQuery(`downtimes:${page.params.uuid ?? ''}`, () =>
    api.downtimes(uuid, localZone)
  );
  const events = createQuery(`events:${page.params.uuid ?? ''}`, () => api.events(uuid), {
    interval: () => 15_000
  });

  const c = $derived(check.data);
  // 时间轴的「现在」跟着事件流轮询的节拍刷新：原 React 版每次渲染都取新的 Date.now()。
  const now = $derived.by(() => {
    void events.data;
    return Date.now();
  });

  let openBody = $state<number | null>(null);
  let retrying = $state(false);

  onMount(() => () => {
    check.detach();
    pings.detach();
    flips.detach();
    downtimes.detach();
    events.detach();
  });

  // 同路由换参不会重挂载（SvelteKit 只更新 page），参数变了重新取数。
  let loadedFor: string | undefined = page.params.uuid;
  $effect(() => {
    const id = uuid;
    if (id === loadedFor) return;
    loadedFor = id;
    openBody = null;
    void check.fetch();
    void pings.fetch();
    void flips.fetch();
    void downtimes.fetch();
    void events.fetch();
  });

  // flips 的查询窗口带 windowMs，pings 到齐后窗口可能变，变了就重取。
  // 初值取当前窗口：立即执行读一次 $derived 快照（避免 state_referenced_locally），
  // 这样 effect 首跑不误触发重取，只有窗口真的变了才 fetch。
  let flipsWindow = (() => windowMs)();
  $effect(() => {
    const w = windowMs;
    if (w === flipsWindow) return;
    flipsWindow = w;
    void flips.fetch();
  });

  function refresh(): void {
    check.invalidate();
    statusFeed.refresh();
    invalidateQuery('checks');
  }

  async function pause(): Promise<void> {
    try {
      await api.pause(uuid);
      refresh();
      toast('已暂停监控');
    } catch (e) {
      toast(message(e), 'error');
    }
  }

  async function resume(): Promise<void> {
    try {
      await api.resume(uuid);
      refresh();
      toast('已恢复，等待新的 ping');
    } catch (e) {
      toast(message(e), 'error');
    }
  }

  async function remove(): Promise<void> {
    try {
      await api.deleteCheck(uuid);
      toast('检查项已删除');
      goto(resolve(''));
    } catch (e) {
      toast(message(e), 'error');
    }
  }

  async function clear(): Promise<void> {
    try {
      await api.clearEvents(uuid);
      refresh();
      pings.invalidate();
      events.invalidate();
      toast('已清空历史，等待新的 ping');
    } catch (e) {
      toast(message(e), 'error');
    }
  }

  async function retryNotice(code: string): Promise<void> {
    retrying = true;
    try {
      await api.retryNotification(code);
      events.invalidate();
      invalidateQuery('notifications');
      toast('已重新发送');
    } catch (e) {
      toast(message(e), 'error');
    } finally {
      retrying = false;
    }
  }

  function uptimeTone(uptime: number): string {
    if (uptime >= 0.999) return 'border-up/40 bg-up/10 text-ink';
    if (uptime >= 0.99) return 'border-late/40 bg-late/10 text-ink';
    return 'border-down/40 bg-down/10 text-ink';
  }
</script>

{#if check.isLoading}
  <div class="text-sm text-ink-soft">加载中…</div>
{:else if check.isError || !c}
  <EmptyState>找不到这个检查项。</EmptyState>
{:else if c}
  <div class="space-y-4">
    <div class="flex items-center gap-2">
      <a href={resolve('')}>
        <Button variant="ghost" size="sm">
          <ArrowLeft size={14} /> 仪表板
        </Button>
      </a>
    </div>

    <div
      class="flex flex-wrap items-start gap-3 rounded-lg border border-line bg-surface p-4 dark:bg-transparent"
    >
      <span class="mt-0.5">
        <StatusGlyph status={c.status} started={c.started} size={22} />
      </span>
      <div class="min-w-0 flex-1">
        <div class="flex min-w-0 flex-wrap items-center gap-2">
          <h1 class="truncate text-lg font-semibold">{c.name || c.uuid}</h1>
          <span class={cx(statusMeta(c.status).text)}>{statusMeta(c.status).label}</span>
          {#if c.flapping}
            <span
              class="rounded bg-late/10 px-1.5 py-0.5 text-xs font-medium text-late-ink"
              title="状态频繁翻转，逐条告警已合并"
            >
              抖动中
            </span>
          {/if}
          {#if c.failure_count}
            <span
              class="rounded bg-late/10 px-1.5 py-0.5 text-xs font-medium text-late-ink"
              title="连续失败 {c.failure_count} 次{c.failure_tolerance
                ? `，容忍 ${c.failure_tolerance} 次`
                : ''}"
            >
              连续失败 {c.failure_count}{c.failure_tolerance ? `/${c.failure_tolerance}` : ''}
            </span>
          {/if}
          {#each c.tags.split(/\s+/).filter(Boolean) as t (t)}
            <span class="rounded bg-canvas px-1.5 py-0.5 text-[11px] text-ink-soft">{t}</span>
          {/each}
        </div>
        {#if c.desc}
          <p class="mt-1 text-sm whitespace-pre-wrap text-ink-soft">{c.desc}</p>
        {/if}
        <div class="mt-2 flex flex-wrap gap-x-5 gap-y-1 text-xs text-ink-soft">
          <span>
            计划：{c.timeout ? `每 ${humanDuration(c.timeout * 1000)}` : `${c.schedule}（${c.tz}）`}
          </span>
          <span>宽限期：{humanDuration(c.grace * 1000)}</span>
          <span>
            下次到期：{c.next_ping
              ? `${formatDateTime(c.next_ping)} · ${fromNow(c.next_ping)}到期`
              : '等待 ping'}
          </span>
          <span>最后 ping：{formatDateTime(c.last_ping)}</span>
          {#if c.last_duration}
            <span>上次运行：{humanDuration(c.last_duration * 1000)}</span>
          {/if}
          <span>累计 ping：{c.n_pings}</span>
        </div>
      </div>
      <div class="flex shrink-0 items-center gap-1">
        {#if c.status === 'paused'}
          <Button size="sm" onclick={resume}>
            <Play size={14} /> 恢复
          </Button>
        {:else}
          <Button size="sm" onclick={pause}>
            <Pause size={14} /> 暂停
          </Button>
        {/if}
        <a href={resolve(`checks/${c.uuid}/edit`)}>
          <Button size="sm">
            <Pencil size={14} /> 编辑
          </Button>
        </a>
        <Button
          size="sm"
          title="删掉全部 ping 记录，状态回到「新建」，宕机统计保留"
          onclick={async () => {
            const ok = await confirm({
              title: '清空历史 ping？',
              description: '状态回到「新建」，宕机统计保留。此操作不可撤销。',
              confirmLabel: '清空',
              danger: true
            });
            if (ok) clear();
          }}
        >
          <Eraser size={14} /> 清空历史
        </Button>
        <Button
          size="sm"
          variant="danger"
          title="删除检查项"
          ariaLabel="删除检查项"
          onclick={async () => {
            const ok = await confirm({
              title: '删除这个检查项？',
              description: '相关的 ping 历史与事件记录会一并删除，此操作不可撤销。',
              confirmLabel: '删除',
              danger: true
            });
            if (ok) remove();
          }}
        >
          <Trash2 size={14} />
        </Button>
      </div>
    </div>

    <div class="space-y-2 rounded-lg border border-line bg-surface p-4 dark:bg-transparent">
      <h2 class="text-sm font-semibold">Ping 地址</h2>
      <div class="flex items-center gap-2">
        <input
          readonly
          aria-label="Ping 地址"
          value={c.ping_url}
          class="min-w-0 flex-1 truncate rounded-md border border-line bg-canvas px-2 py-1 font-mono text-xs"
        />
        <CopyButton value={c.ping_url} label="复制" />
      </div>
      <div class="flex items-center gap-2">
        <input
          readonly
          aria-label="检查项 UUID"
          value={c.uuid}
          class="min-w-0 flex-1 truncate rounded-md border border-line bg-canvas px-2 py-1 font-mono text-xs"
        />
        <CopyButton value={c.uuid} label="复制 UUID" />
      </div>
      <p class="text-xs text-ink-soft">
        在上面的地址后面接以下后缀，发送不同信号；不接后缀等同于 <code>/success</code>：
      </p>
      <ul class="space-y-1">
        {#each SIGNALS as sig (sig.suffix)}
          <li class="flex items-center gap-2 text-xs">
            <code class="w-20 shrink-0">{sig.suffix || '（不接）'}</code>
            <span class="min-w-0 flex-1 truncate text-ink-soft" title={sig.meaning}>
              {sig.meaning}
            </span>
            <CopyButton value={c.ping_url + sig.suffix} />
          </li>
        {/each}
      </ul>
    </div>

    <div class="grid gap-4 lg:grid-cols-2">
      <div class="space-y-2 rounded-lg border border-line bg-surface p-4 dark:bg-transparent">
        <h2 class="text-sm font-semibold">最近 {windowLabel(windowMs)}</h2>
        <Timeline flips={flips.data?.flips ?? []} status={c.status} {windowMs} {now} />
      </div>
      <div class="space-y-2 rounded-lg border border-line bg-surface p-4 dark:bg-transparent">
        <h2 class="text-sm font-semibold">月度可用率（{localZone}）</h2>
        {#if downtimes.data}
          <div class="flex flex-wrap gap-1.5">
            {#each downtimes.data.downtimes as d (d.boundary)}
              <div
                title={d.no_data
                  ? '检查项当时还不存在'
                  : `${d.count} 次宕机，共 ${humanDuration(d.seconds * 1000)} · ${(d.uptime * 100).toFixed(2)}% 可用`}
                class={cx(
                  'w-20 rounded-md border px-2 py-1.5 text-center text-[11px]',
                  d.no_data ? 'border-dashed border-line text-ink-soft' : uptimeTone(d.uptime)
                )}
              >
                <div class="font-medium">{d.boundary.slice(0, 7)}</div>
                <div>{d.no_data ? '无数据' : `${(d.uptime * 100).toFixed(1)}%`}</div>
              </div>
            {/each}
          </div>
        {:else}
          <div class="text-xs text-ink-soft">加载中…</div>
        {/if}
      </div>
    </div>

    <EventStream
      events={events.data?.events ?? []}
      loading={events.isLoading}
      onRetry={retryNotice}
      {retrying}
    />

    <div class="space-y-2 rounded-lg border border-line bg-surface p-4 dark:bg-transparent">
      <h2 class="text-sm font-semibold">Ping 记录</h2>
      {#if (pings.data?.pings ?? []).length === 0}
        <EmptyState>从未收到 ping。</EmptyState>
      {:else}
        <table class="w-full text-xs">
          <caption class="sr-only">Ping 记录</caption>
          <thead class="text-left text-ink-soft">
            <tr>
              <th scope="col" class="py-1 font-medium">#</th>
              <th scope="col" class="py-1 font-medium">类型</th>
              <th scope="col" class="py-1 font-medium">时间</th>
              <th scope="col" class="py-1 font-medium">时长</th>
              <th scope="col" class="py-1 font-medium">退出码</th>
              <th scope="col" class="py-1 font-medium">方法</th>
              <th scope="col" class="py-1 font-medium">来源</th>
              <th scope="col" class="py-1 font-medium">UA</th>
              <th scope="col" class="py-1">
                <span class="sr-only">请求体</span>
              </th>
            </tr>
          </thead>
          <tbody>
            {#each pings.data?.pings ?? [] as p (p.n)}
              <tr class={cx('border-t border-line', p.type === 'fail' && 'bg-down/5')}>
                <td class="py-1 text-ink-soft">{p.n}</td>
                <td class={cx('py-1', p.type === 'fail' && 'font-medium text-down-ink')}>
                  {pingKindLabel(p.type)}
                </td>
                <td class="py-1">{formatDateTime(p.date)}</td>
                <td class="py-1">{p.duration ? humanDuration(p.duration * 1000) : '—'}</td>
                <td
                  class={cx('py-1', p.exit_status ? 'font-medium text-down-ink' : 'text-ink-soft')}
                >
                  {p.exit_status !== undefined && p.exit_status !== null ? p.exit_status : '—'}
                </td>
                <td class="py-1">{p.method || 'GET'}</td>
                <td class="py-1 font-mono">{p.remote_addr}</td>
                <td class="max-w-40 truncate py-1 text-ink-soft" title={p.ua}>{p.ua}</td>
                <td class="py-1 text-right">
                  {#if p.body_url}
                    <button
                      class="underline"
                      onclick={() => (openBody = openBody === p.n ? null : p.n)}
                    >
                      {openBody === p.n ? '收起' : '请求体'}
                    </button>
                  {/if}
                </td>
              </tr>
              {#if openBody === p.n}
                <PingBodyRow uuid={c.uuid} n={p.n} />
              {/if}
            {/each}
          </tbody>
        </table>
      {/if}
    </div>
  </div>
{/if}
