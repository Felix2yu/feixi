<script lang="ts">
  import { page } from '$app/state';
  import { resolve } from '$app/paths';
  import { Moon, Sun } from '@lucide/svelte';
  import { onMount } from 'svelte';
  import type { Snippet } from 'svelte';
  import { api } from '../../lib/api';
  import { cx } from '../../lib/cx';
  import { createQuery } from '../../lib/query.svelte';
  import { preferredTheme, toggleTheme, watchSystemTheme, type Theme } from '../../lib/theme';

  let { children }: { children: Snippet } = $props();

  // path 是给 resolve() 的 pathname 形态（无前导斜杠；本仓路由都在 (app) 组里，
  // route id 形态要带组名），isActive 再把它还原成 URL 路径来比对。
  // 字面量类型必须显式标注，否则会被拓宽成 string 而过不了 resolve() 的类型检查。
  type NavLink = {
    path: '' | 'channels' | 'badges' | 'history' | 'settings';
    label: string;
    end?: boolean;
  };
  const links: NavLink[] = [
    { path: '', label: '仪表板', end: true },
    { path: 'channels', label: '通知渠道' },
    { path: 'badges', label: '徽章' },
    { path: 'history', label: '通知历史' },
    { path: 'settings', label: '设置' }
  ];

  const project = createQuery('project', api.project);
  const projectLine = $derived(
    project.data
      ? `${project.data.name} · ${project.data.check_count}${project.data.max_checks > 0 ? `/${project.data.max_checks}` : ''} 检查项`
      : '…'
  );
  let theme = $state<Theme>(preferredTheme());
  let online = $state(typeof navigator === 'undefined' ? true : navigator.onLine);

  function isActive(target: string, end?: boolean): boolean {
    const url = target === '' ? '/' : `/${target}`;
    const path = page.url.pathname;
    if (end) return path === url;
    return path === url || path.startsWith(`${url}/`);
  }

  onMount(() => {
    const unwatch = watchSystemTheme((next) => (theme = next));
    const handleOnline = () => (online = true);
    const handleOffline = () => (online = false);
    window.addEventListener('online', handleOnline);
    window.addEventListener('offline', handleOffline);
    return () => {
      unwatch();
      window.removeEventListener('online', handleOnline);
      window.removeEventListener('offline', handleOffline);
      project.detach();
    };
  });
</script>

<div class="min-h-full">
  <header
    class="sticky top-0 z-40 border-b border-line bg-surface/90 backdrop-blur dark:bg-canvas/90"
  >
    <div class="mx-auto flex max-w-6xl items-center gap-x-4 px-4 py-2.5">
      <div class="flex min-w-0 items-center gap-4">
        <span class="shrink-0 text-sm font-semibold">飞檄</span>
        <nav class="flex min-w-0 items-center gap-1 overflow-x-auto whitespace-nowrap">
          {#each links as l (l.path)}
            <a
              href={resolve(l.path)}
              aria-current={isActive(l.path, l.end) ? 'page' : undefined}
              class={cx(
                'rounded-md px-2 py-1 text-sm',
                isActive(l.path, l.end)
                  ? 'bg-accent text-accent-ink'
                  : 'text-ink-soft hover:text-ink'
              )}
            >
              {l.label}
            </a>
          {/each}
        </nav>
      </div>
      <div class="ml-auto flex shrink-0 items-center gap-2">
        <span class="hidden text-xs text-ink-soft sm:block">
          {projectLine}
        </span>
        <button
          type="button"
          onclick={() => (theme = toggleTheme())}
          title={theme === 'dark' ? '切到浅色' : '切到深色'}
          aria-label={theme === 'dark' ? '切到浅色' : '切到深色'}
          class="rounded-md p-1.5 text-ink-soft hover:bg-canvas hover:text-ink"
        >
          {#if theme === 'dark'}
            <Sun size={16} />
          {:else}
            <Moon size={16} />
          {/if}
        </button>
      </div>
    </div>
  </header>
  {#if !online}
    <div
      role="status"
      class="border-b border-amber-300 bg-amber-50 px-4 py-2 text-center text-xs text-amber-900 dark:border-amber-800 dark:bg-amber-950 dark:text-amber-200"
    >
      当前离线：飞檄不缓存监控数据，恢复联网后才能查看与操作。
    </div>
  {/if}
  <main class="mx-auto max-w-6xl px-4 py-5">
    {@render children()}
  </main>
</div>
