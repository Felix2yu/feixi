<script lang="ts">
  import { ArrowDown, ArrowUp, Pause, Pencil, Play, Plus, Trash2 } from '@lucide/svelte';
  import { resolve } from '$app/paths';
  import { onMount } from 'svelte';
  import Banner from '../../lib/components/Banner.svelte';
  import Button from '../../lib/components/Button.svelte';
  import CopyButton from '../../lib/components/CopyButton.svelte';
  import EmptyState from '../../lib/components/EmptyState.svelte';
  import Select from '../../lib/components/Select.svelte';
  import StatusGlyph from '../../lib/components/StatusGlyph.svelte';
  import { api } from '../../lib/api';
  import { cx } from '../../lib/cx';
  import { confirm } from '../../lib/confirm.svelte';
  import { createQuery, invalidateQuery } from '../../lib/query.svelte';
  import { defaultSort, nextSort, sortChecks, type SortKey, type SortState } from '../../lib/sort';
  import { statusFeed } from '../../lib/statusFeed.svelte';
  import { countdown, fromNow, humanDuration } from '../../lib/time';
  import { message, toast } from '../../lib/toast.svelte';
  import type { Check, Display } from '../../lib/types';

  const SORT_KEY = 'feixi-sort';

  // 排序选择留在本地：仪表板每次刷新都重画，不该被服务端参数牵着走。
  function initialSort(): SortState {
    const raw = localStorage.getItem(SORT_KEY);
    if (!raw) return defaultSort;
    try {
      const parsed = JSON.parse(raw) as SortState;
      if (typeof parsed?.key === 'string' && typeof parsed?.desc === 'boolean') return parsed;
    } catch {
      // 存坏了就回到默认
    }
    return defaultSort;
  }

  const stamp = (iso: string | null | undefined): number | null => {
    if (!iso) return null;
    const ms = Date.parse(iso);
    return Number.isNaN(ms) ? null : ms;
  };

  function plan(c: Check): string {
    if (c.timeout) return `每 ${humanDuration(c.timeout * 1000)}`;
    if (c.schedule) return `${c.schedule}（${c.tz}）`;
    return '—';
  }

  // dueCell wording per state: only a live check has something to count down to.
  function dueCell(status: Display, started: boolean, next: string | null, now: number): string {
    if (started) return '运行中';
    if (status === 'new') return '等待 ping';
    if (status === 'paused') return '已暂停';
    if (status === 'down') return '已宕机';
    if (!next) return '—';
    return countdown(next, now);
  }

  function dotClass(status: Display): string {
    const map: Record<string, string> = {
      up: 'bg-up',
      grace: 'bg-late',
      down: 'bg-down',
      new: 'bg-idle',
      paused: 'bg-idle',
      started: 'bg-idle'
    };
    return map[status] ?? 'bg-idle';
  }

  // 活状态（轮询 feed）盖过列表里的静态快照：暂停后要等 feed 刷新才看得出来。
  function rowStatus(c: Check): Display {
    return live.get(c.uuid)?.status ?? c.status;
  }

  function rowStarted(c: Check): boolean {
    return live.get(c.uuid)?.started ?? c.started;
  }

  function rowDue(c: Check): string {
    const d = live.get(c.uuid);
    return dueCell(rowStatus(c), rowStarted(c), d?.next_ping ?? c.next_ping, Date.now());
  }

  function rowLastPing(c: Check): string {
    return fromNow(live.get(c.uuid)?.last_ping ?? c.last_ping);
  }

  function tagDot(tag: string): string | null {
    const status = statusFeed.feed?.tags[tag];
    return status ? dotClass(status) : null;
  }

  let search = $state('');
  let tags = $state<string[]>([]);
  let statusFilter = $state('');
  let sort = $state<SortState>(initialSort());
  let selected = $state<string[]>([]);
  let bulkPending = $state(false);

  const checks = createQuery('checks', api.checks);
  const live = $derived(new Map((statusFeed.feed?.details ?? []).map((d) => [d.code, d])));
  const all = $derived(checks.data?.checks ?? []);
  const allTags = $derived(
    Array.from(new Set(all.flatMap((c) => c.tags.split(/\s+/).filter(Boolean)))).sort()
  );
  const visible = $derived(
    all.filter((c) => {
      const status = rowStatus(c);
      const needle = search.trim().toLowerCase();
      if (needle && !`${c.name} ${c.tags} ${c.slug} ${c.uuid}`.toLowerCase().includes(needle))
        return false;
      if (tags.length && !tags.every((t) => c.tags.split(/\s+/).includes(t))) return false;
      if (statusFilter === 'started') return !!live.get(c.uuid)?.started;
      if (statusFilter && status !== statusFilter) return false;
      return true;
    })
  );
  const shown = $derived(
    sortChecks(visible, sort, (c) => {
      const d = live.get(c.uuid);
      const started = d?.started ?? c.started;
      return {
        name: c.name || c.uuid,
        status: started ? 'started' : (d?.status ?? c.status),
        due: stamp(d?.next_ping ?? c.next_ping),
        lastPing: stamp(d?.last_ping ?? c.last_ping)
      };
    })
  );
  const selectedVisible = $derived(shown.filter((c) => selected.includes(c.uuid)));
  const allSelected = $derived(shown.length > 0 && selectedVisible.length === shown.length);

  onMount(() => {
    statusFeed.attach();
    return () => {
      statusFeed.detach();
      checks.detach();
    };
  });

  function changeSort(key: SortKey): void {
    const next = nextSort(sort, key);
    sort = next;
    localStorage.setItem(SORT_KEY, JSON.stringify(next));
  }

  async function pause(c: Check): Promise<void> {
    try {
      await api.pause(c.uuid);
      invalidateQuery('checks');
      statusFeed.refresh();
      toast('已暂停监控');
    } catch (e) {
      toast(message(e), 'error');
    }
  }

  async function resume(c: Check): Promise<void> {
    try {
      await api.resume(c.uuid);
      invalidateQuery('checks');
      toast('已恢复，等待新的 ping');
    } catch (e) {
      toast(message(e), 'error');
    }
  }

  async function remove(c: Check): Promise<void> {
    try {
      await api.deleteCheck(c.uuid);
      invalidateQuery('checks');
      toast('检查项已删除');
    } catch (e) {
      toast(message(e), 'error');
    }
  }

  const bulkActions = {
    pause: (c: Check) => api.pause(c.uuid),
    resume: (c: Check) => api.resume(c.uuid),
    remove: (c: Check) => api.deleteCheck(c.uuid),
    clear: (c: Check) => api.clearEvents(c.uuid)
  };
  const bulkLabels: Record<keyof typeof bulkActions, string> = {
    pause: '已暂停',
    resume: '已恢复',
    remove: '已删除',
    clear: '已清空历史'
  };

  async function bulk(action: keyof typeof bulkActions): Promise<void> {
    bulkPending = true;
    try {
      const targets = selected
        .map((uuid) => all.find((c) => c.uuid === uuid))
        .filter((c): c is Check => !!c);
      // 只对合用的下手：恢复只发给暂停中的，暂停只发给还活着的。
      const picked =
        action === 'pause'
          ? targets.filter((c) => c.status !== 'paused')
          : action === 'resume'
            ? targets.filter((c) => c.status === 'paused')
            : targets;
      const run: (c: Check) => Promise<unknown> = bulkActions[action];
      const results = await Promise.allSettled(picked.map((c) => run(c)));
      const ok = results.filter((r) => r.status === 'fulfilled').length;
      const failed = results.length - ok;
      const done = bulkLabels[action];
      toast(
        failed > 0 ? `${done} ${ok} 项，失败 ${failed} 项` : `${done} ${ok} 项`,
        failed > 0 ? 'error' : 'ok'
      );
      selected = [];
      invalidateQuery('checks');
      statusFeed.refresh();
    } catch (e) {
      toast(message(e), 'error');
    } finally {
      bulkPending = false;
    }
  }
</script>

{#snippet sortHeader(label: string, hint: string, sortKey: SortKey, headerClass: string)}
  <button
    type="button"
    title={hint}
    aria-label={sort.key === sortKey
      ? `${hint}，当前${sort.desc ? '降序' : '升序'}，点击切换`
      : `${hint}，点击排序`}
    onclick={() => changeSort(sortKey)}
    class={cx('hover:text-ink', sort.key === sortKey && 'text-ink', headerClass)}
  >
    {#if label}
      <span>{label}</span>
    {/if}
    {#if sort.key === sortKey}
      {#if sort.desc}
        <ArrowDown size={11} />
      {:else}
        <ArrowUp size={11} />
      {/if}
    {:else}
      <ArrowDown size={11} class="opacity-30" />
    {/if}
  </button>
{/snippet}

{#if checks.isLoading}
  <div class="text-sm text-ink-soft">加载中…</div>
{:else}
  <h1 class="sr-only">仪表板 · 检查项</h1>
  <div class="flex flex-wrap items-center gap-2">
    <input
      value={search}
      oninput={(e) => (search = e.currentTarget.value)}
      placeholder="搜索名称、标签或 UUID"
      aria-label="搜索检查项"
      class="min-w-40 flex-1 rounded-md border border-line bg-surface px-2.5 py-1.5 text-sm outline-none focus:border-ink-soft dark:bg-transparent"
    />
    <Select
      className="w-36!"
      value={statusFilter}
      onchange={(e) => (statusFilter = e.currentTarget.value)}
      ariaLabel="按状态筛选"
    >
      <option value="">全部状态</option>
      <option value="new">新建</option>
      <option value="paused">已暂停</option>
      <option value="started">运行中</option>
      <option value="up">正常</option>
      <option value="grace">延迟</option>
      <option value="down">宕机</option>
    </Select>
    <a href={resolve('checks/new')}>
      <Button variant="primary" size="md">
        <Plus size={16} /> 新建检查项
      </Button>
    </a>
  </div>

  {#if allTags.length > 0}
    <div class="flex flex-wrap items-center gap-1.5">
      {#each allTags as tag (tag)}
        <button
          type="button"
          aria-pressed={tags.includes(tag)}
          onclick={() =>
            (tags = tags.includes(tag) ? tags.filter((t) => t !== tag) : [...tags, tag])}
          class={cx(
            'rounded-full border px-2 py-0.5 text-xs',
            tags.includes(tag)
              ? 'border-ink bg-accent text-accent-ink'
              : 'border-line bg-surface text-ink-soft'
          )}
        >
          {#if tagDot(tag)}
            <span
              aria-hidden="true"
              class={cx('mr-1 inline-block h-1.5 w-1.5 rounded-full', tagDot(tag))}
            ></span>
          {/if}
          {tag}
        </button>
      {/each}
    </div>
  {/if}

  {#if selected.length > 0}
    <div
      class="flex items-center gap-2 rounded-lg border border-line bg-surface px-3 py-1.5 text-xs dark:bg-transparent"
    >
      <span class="shrink-0 font-medium">已选 {selected.length} 项</span>
      <Button size="sm" onclick={() => bulk('pause')} disabled={bulkPending}>
        <Pause size={13} /> 暂停
      </Button>
      <Button size="sm" onclick={() => bulk('resume')} disabled={bulkPending}>
        <Play size={13} /> 恢复
      </Button>
      <Button
        size="sm"
        title={`删除选中的 ${selected.length} 项检查项？`}
        variant="danger"
        disabled={bulkPending}
        onclick={async () => {
          const ok = await confirm({
            title: `删除选中的 ${selected.length} 项检查项？`,
            description: '相关的 ping 历史与事件记录会一并删除，此操作不可撤销。',
            confirmLabel: '删除',
            danger: true
          });
          if (ok) bulk('remove');
        }}
      >
        <Trash2 size={13} />
      </Button>
      <Button size="sm" variant="ghost" className="ml-auto" onclick={() => (selected = [])}>
        取消
      </Button>
    </div>
  {/if}

  {#if checks.isError}
    <Banner tone="error" title="检查项加载失败">
      {checks.error instanceof Error ? checks.error.message : '请稍后刷新页面重试。'}
    </Banner>
  {:else if visible.length === 0}
    <EmptyState>
      {all.length === 0 ? '还没有检查项，点右上角新建一个。' : '没有匹配的检查项。'}
    </EmptyState>
  {:else}
    <div class="overflow-hidden rounded-lg border border-line bg-surface dark:bg-transparent">
      <div
        class="flex items-center gap-3 border-b border-line px-3 py-2 text-xs font-medium text-ink-soft"
      >
        {@render sortHeader(
          '',
          '按状态排序',
          'status',
          'flex w-4 shrink-0 items-center justify-center'
        )}
        <div class="flex min-w-0 flex-1 items-center gap-2">
          <input
            type="checkbox"
            aria-label="全选"
            checked={allSelected}
            onchange={() => (selected = allSelected ? [] : shown.map((c) => c.uuid))}
            class="size-3.5 shrink-0"
          />
          {@render sortHeader('名称', '按名称排序', 'name', 'flex items-center gap-1')}
          <span class="hidden truncate font-normal sm:inline">/ Ping 地址</span>
        </div>
        <span class="hidden w-24 shrink-0 sm:block">计划</span>
        {@render sortHeader(
          '下次到期',
          '按下次到期排序',
          'due',
          'hidden w-24 shrink-0 items-center gap-1 sm:flex'
        )}
        {@render sortHeader(
          '最后 ping',
          '按最后 ping 排序',
          'last_ping',
          'hidden w-20 shrink-0 items-center gap-1 sm:flex'
        )}
        <span class="w-32 text-right">操作</span>
      </div>
      {#each shown as c (c.uuid)}
        <div class="flex items-center gap-3 border-b border-line px-3 py-2 last:border-b-0">
          <span class="flex w-4 shrink-0 justify-center">
            <StatusGlyph status={rowStatus(c)} started={rowStarted(c)} />
          </span>
          <div class="min-w-0 flex-1">
            <div class="flex min-w-0 items-center gap-2">
              <input
                type="checkbox"
                aria-label="选中 {c.name || c.uuid}"
                checked={selected.includes(c.uuid)}
                onchange={(e) =>
                  (selected = e.currentTarget.checked
                    ? [...selected, c.uuid]
                    : selected.filter((u) => u !== c.uuid))}
                class="size-3.5 shrink-0"
              />
              <a href={resolve(`checks/${c.uuid}`)} class="truncate font-medium hover:underline">
                {c.name || c.uuid}
              </a>
              <!-- 标签在窄屏让位给名称：详情与筛选都还能用 -->
              <span class="hidden shrink-0 items-center gap-1 sm:flex">
                {#each c.tags.split(/\s+/).filter(Boolean) as t (t)}
                  <span class="rounded bg-canvas px-1.5 py-0.5 text-[11px] text-ink-soft">{t}</span>
                {/each}
              </span>
            </div>
            <div class="truncate font-mono text-[11px] text-ink-soft">
              {c.slug ? `/ping/${c.slug}` : `/ping/${c.uuid}`}
            </div>
          </div>
          <span
            class="hidden w-24 shrink-0 truncate text-xs text-ink-soft sm:block"
            title={plan(c)}
          >
            {plan(c)}
          </span>
          <span class="hidden w-24 shrink-0 truncate text-xs sm:block" title={c.next_ping ?? ''}>
            {rowDue(c)}
          </span>
          <span
            class="hidden w-20 shrink-0 truncate text-xs text-ink-soft sm:block"
            title={rowLastPing(c)}
          >
            {rowLastPing(c)}
          </span>
          <div class="ml-auto flex shrink-0 items-center justify-end gap-1">
            <CopyButton value={c.ping_url} />
            {#if rowStatus(c) === 'paused'}
              <Button
                size="sm"
                variant="ghost"
                title="恢复监控"
                ariaLabel="恢复监控"
                onclick={() => resume(c)}
              >
                <Play size={14} />
              </Button>
            {:else}
              <Button
                size="sm"
                variant="ghost"
                title="暂停监控"
                ariaLabel="暂停监控"
                onclick={() => pause(c)}
              >
                <Pause size={14} />
              </Button>
            {/if}
            <a href={resolve(`checks/${c.uuid}/edit`)}>
              <Button size="sm" variant="ghost" title="编辑" ariaLabel="编辑">
                <Pencil size={14} />
              </Button>
            </a>
            <Button
              size="sm"
              variant="ghost"
              title="删除"
              ariaLabel="删除"
              onclick={async () => {
                const ok = await confirm({
                  title: `删除检查项“${c.name || c.uuid}”？`,
                  description: '相关的 ping 历史与事件记录会一并删除，此操作不可撤销。',
                  confirmLabel: '删除',
                  danger: true
                });
                if (ok) remove(c);
              }}
            >
              <Trash2 size={14} class="text-down-ink" />
            </Button>
          </div>
        </div>
      {/each}
    </div>
  {/if}
{/if}
