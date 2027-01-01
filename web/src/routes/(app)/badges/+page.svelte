<script lang="ts">
  import { onMount } from 'svelte';
  import CopyButton from '../../../lib/components/CopyButton.svelte';
  import EmptyState from '../../../lib/components/EmptyState.svelte';
  import { api } from '../../../lib/api';
  import { cx } from '../../../lib/cx';
  import { createQuery } from '../../../lib/query.svelte';

  type Variant = 'svg' | 'json' | 'shields' | 'svg3' | 'json3' | 'shields3';

  const variants: Array<{ key: Variant; label: string; note: string }> = [
    { key: 'svg', label: 'SVG（两态）', note: '延迟算正常' },
    { key: 'svg3', label: 'SVG（三态）', note: '延迟显示为 late' },
    { key: 'shields', label: 'shields.io', note: '给 shields 用的 JSON' },
    { key: 'json', label: 'JSON', note: '含 total/grace/down' }
  ];

  const badges = createQuery('badges', api.badges);
  const checks = createQuery('checks', api.checks);
  const project = createQuery('project', api.project);
  let variant = $state<Variant>('svg3');

  onMount(() => () => {
    badges.detach();
    checks.detach();
    project.detach();
  });

  const entries = $derived(Object.entries(badges.data?.badges ?? {}));
  const statusPageURL = $derived(
    project.data
      ? `${project.data.site_root.replace(/\/+$/, '')}/status/${project.data.badge_key}`
      : ''
  );
  const checkList = $derived(checks.data?.checks ?? []);

  // 徽章列表统一用三态地址；变体选择是 $state，模板里调用才拿得到当前值
  function pickUrl(urls: Record<string, string>): string {
    return urls[variant];
  }

  function isSvgVariant(): boolean {
    return variant === 'svg' || variant === 'svg3';
  }

  function badgeUrl(url: string): string {
    return url.replace('/b/2/', '/b/3/');
  }
</script>

{#if badges.isLoading}
  <div class="text-sm text-ink-soft">加载中…</div>
{:else}
  <div class="space-y-4">
    <div>
      <h1 class="text-base font-semibold">状态徽章</h1>
      <p class="mt-1 text-xs text-ink-soft">
        徽章地址带签名，公开也没法猜；把它贴进 README
        或内部门户即可。改地址需要重新生成，签名与项目密钥绑定。
      </p>
    </div>

    {#if statusPageURL}
      <div class="space-y-2 rounded-lg border border-line bg-surface p-4 dark:bg-transparent">
        <h2 class="text-sm font-semibold">对外状态页</h2>
        <p class="text-xs text-ink-soft">
          只读的公开状态页，不带任何管理入口；地址含项目密钥，无法被猜到，可直接发给外部团队或挂到内部门户。
        </p>
        <div class="flex flex-wrap items-center gap-2">
          <input
            readonly
            aria-label="状态页地址"
            value={statusPageURL}
            class="max-w-xl min-w-0 flex-1 truncate rounded border border-line bg-canvas px-2 py-1 font-mono text-[11px]"
          />
          <CopyButton value={statusPageURL} />
          <a
            href={statusPageURL}
            target="_blank"
            rel="noreferrer external"
            class="rounded-md border border-line px-2.5 py-1 text-xs text-ink-soft hover:text-ink"
          >
            打开
          </a>
        </div>
      </div>
    {/if}

    <div class="flex flex-wrap gap-2">
      {#each variants as v (v.key)}
        <button
          type="button"
          aria-pressed={variant === v.key}
          onclick={() => (variant = v.key)}
          class={cx(
            'rounded-md border px-2.5 py-1 text-xs',
            variant === v.key ? 'border-ink bg-accent text-accent-ink' : 'border-line text-ink-soft'
          )}
          title={v.note}
        >
          {v.label}
        </button>
      {/each}
    </div>

    <div class="space-y-2 rounded-lg border border-line bg-surface p-4 dark:bg-transparent">
      <h2 class="text-sm font-semibold">项目与标签</h2>
      {#if entries.length === 0}
        <EmptyState>还没有检查项。</EmptyState>
      {:else}
        {#each entries as [tag, urls] (tag)}
          <div class="flex flex-wrap items-center gap-2 border-b border-line py-2 last:border-b-0">
            <span class="w-28 shrink-0 text-xs font-medium">
              {tag === '*' ? '全部' : tag}
            </span>
            {#if isSvgVariant()}
              <img src={pickUrl(urls)} alt={tag === '*' ? '全部' : tag} class="h-5" />
            {:else}
              <code class="text-[11px] text-ink-soft">GET {pickUrl(urls)}</code>
            {/if}
            <input
              readonly
              aria-label="{tag === '*' ? '全部' : tag} 徽章地址"
              value={pickUrl(urls)}
              class="max-w-md min-w-0 flex-1 truncate rounded border border-line bg-canvas px-2 py-1 font-mono text-[11px]"
            />
            <CopyButton value={isSvgVariant() ? `![飞檄](${pickUrl(urls)})` : pickUrl(urls)} />
          </div>
        {/each}
      {/if}
    </div>

    <div class="space-y-2 rounded-lg border border-line bg-surface p-4 dark:bg-transparent">
      <h2 class="text-sm font-semibold">单个检查项</h2>
      {#each checkList as c (c.uuid)}
        <div class="flex flex-wrap items-center gap-2 border-b border-line py-2 last:border-b-0">
          <span class="w-40 shrink-0 truncate text-xs">{c.name || c.uuid}</span>
          <img src={badgeUrl(c.badge_url)} alt={c.name} class="h-5" />
          <input
            readonly
            aria-label="{c.name || c.uuid} 徽章地址"
            value={badgeUrl(c.badge_url)}
            class="max-w-md min-w-0 flex-1 truncate rounded border border-line bg-canvas px-2 py-1 font-mono text-[11px]"
          />
          <CopyButton value={`![飞檄](${badgeUrl(c.badge_url)})`} />
        </div>
      {/each}
    </div>
  </div>
{/if}
