<script lang="ts">
  import { page } from '$app/state';
  import { Link as LinkIcon } from '@lucide/svelte';
  import { onMount } from 'svelte';
  import StatusGlyph from '../../../lib/components/StatusGlyph.svelte';
  import { ApiError, api } from '../../../lib/api';
  import { cx } from '../../../lib/cx';
  import { createQuery } from '../../../lib/query.svelte';
  import { statusMeta } from '../../../lib/status';
  import { formatDateTime, fromNow } from '../../../lib/time';
  import type { StatusPageData } from '../../../lib/types';

  const REFRESH_MS = 5000;

  const banners = {
    ok: {
      cls: 'border-up/30 bg-up/10 text-up-ink',
      title: '所有系统运行正常',
      sub: '全部检查项都在按时上报。'
    },
    grace: {
      cls: 'border-late/30 bg-late/10 text-late-ink',
      title: '部分服务信号延迟',
      sub: '有检查项未按时上报，仍在宽限期内。'
    },
    down: {
      cls: 'border-down/30 bg-down/10 text-down-ink',
      title: '部分服务异常',
      sub: '有检查项已超过宽限期未恢复。'
    }
  } as const;

  const key = page.params.key ?? '';
  const q = createQuery(`status-page:${key}`, () => api.statusPage(key), {
    interval: () => REFRESH_MS
  });
  const data = $derived(q.data);

  onMount(() => () => q.detach());

  $effect(() => {
    const current = q.data;
    if (!current) return;
    const headline =
      current.summary === 'down'
        ? `${current.down} 项宕机`
        : current.summary === 'grace'
          ? `${current.grace} 项延迟`
          : '全部正常';
    document.title = `${headline} · ${current.project}`;
    return () => {
      document.title = '飞檄';
    };
  });

  function headline(d: StatusPageData): string {
    return `${banners[d.summary].title}${d.summary === 'down' && d.down > 0 ? ` · ${d.down} 项宕机` : ''}${d.summary === 'grace' && d.grace > 0 ? ` · ${d.grace} 项延迟` : ''}`;
  }
</script>

<div class="min-h-full bg-canvas">
  <div class="mx-auto max-w-2xl px-4 py-10 sm:py-14">
    {#if q.isLoading}
      <div class="py-20 text-center text-sm text-ink-soft">加载中…</div>
    {:else if q.isError || !data}
      <div
        class="rounded-lg border border-line bg-surface px-6 py-16 text-center dark:bg-transparent"
      >
        <p class="text-sm font-semibold">状态页不可用</p>
        <p class="mt-1 text-xs text-ink-soft">
          {#if q.error instanceof ApiError && q.error.status === 404}
            链接无效或已被更换，请向服务提供方索取最新地址。
          {:else}
            暂时无法获取状态，请稍后刷新重试。
          {/if}
        </p>
      </div>
    {:else if data}
      <div class="space-y-5">
        <header class="flex flex-wrap items-end justify-between gap-2">
          <div>
            <h1 class="text-xl font-semibold">{data.project}</h1>
            <p class="mt-0.5 text-xs text-ink-soft">服务运行状态</p>
          </div>
          <span class="text-xs text-ink-soft">更新于 {formatDateTime(data.updated_at)}</span>
        </header>

        <div
          class={cx(
            'flex items-center gap-3 rounded-xl border px-5 py-4',
            banners[data.summary].cls
          )}
        >
          <StatusGlyph
            status={data.summary === 'ok' ? 'up' : data.summary}
            started={false}
            size={28}
          />
          <div>
            <div class="text-base font-semibold">{headline(data)}</div>
            <div class="text-xs opacity-80">{banners[data.summary].sub}</div>
          </div>
        </div>

        {#if data.checks.length === 0}
          <div
            class="rounded-lg border border-line bg-surface px-4 py-10 text-center text-sm text-ink-soft dark:bg-transparent"
          >
            暂无可展示的检查项。
          </div>
        {:else}
          <div
            class="divide-y divide-line overflow-hidden rounded-lg border border-line bg-surface dark:bg-transparent"
          >
            {#each data.checks as c, i (i)}
              <div
                class={cx(
                  'flex items-center gap-3 px-4 py-3',
                  c.status === 'paused' && 'opacity-60'
                )}
              >
                <span class="shrink-0">
                  <StatusGlyph status={c.status} started={c.started} />
                </span>
                <div class="min-w-0 flex-1">
                  <div class="flex min-w-0 flex-wrap items-center gap-x-2 gap-y-1">
                    <span class="truncate text-sm font-medium">{c.name}</span>
                    {#if c.flapping}
                      <span class="rounded bg-late/10 px-1.5 py-0.5 text-[11px] text-late-ink">
                        抖动中
                      </span>
                    {/if}
                    {#each c.tags.split(/\s+/).filter(Boolean) as t (t)}
                      <span class="rounded bg-canvas px-1.5 py-0.5 text-[11px] text-ink-soft">
                        {t}
                      </span>
                    {/each}
                  </div>
                  <div class="mt-0.5 text-xs text-ink-soft">
                    {#if c.status === 'new'}
                      等待首个信号
                    {:else if c.status === 'paused'}
                      监控已暂停
                    {:else if c.started}
                      任务运行中
                    {:else}
                      最后信号 {fromNow(c.last_ping)}
                    {/if}
                  </div>
                </div>
                <span class={cx('shrink-0 text-sm font-medium', statusMeta(c.status).text)}>
                  {statusMeta(c.status).label}
                </span>
              </div>
            {/each}
          </div>
        {/if}

        <footer class="flex items-center justify-center gap-1.5 pb-4 text-[11px] text-ink-soft">
          <LinkIcon size={12} />每 {REFRESH_MS / 1000} 秒自动刷新 · 由飞檄提供
        </footer>
      </div>
    {/if}
  </div>
</div>
