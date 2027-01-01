<script lang="ts">
  import { onMount } from 'svelte';
  import Button from '../../../lib/components/Button.svelte';
  import CopyButton from '../../../lib/components/CopyButton.svelte';
  import Input from '../../../lib/components/Input.svelte';
  import Toggle from '../../../lib/components/Toggle.svelte';
  import { api } from '../../../lib/api';
  import { createQuery, invalidateQuery } from '../../../lib/query.svelte';
  import { message, toast } from '../../../lib/toast.svelte';

  const project = createQuery('project', api.project);
  let name = $state<string | null>(null);

  onMount(() => () => project.detach());

  const info = $derived(project.data);
  const draft = $derived(name ?? info?.name ?? '');
  const dirty = $derived(info !== undefined && draft !== info.name && draft.trim() !== '');

  const create = $derived(
    info
      ? `curl ${info.site_root}/api/v3/checks/ \\\n  --header 'Content-Type: application/json' \\\n  --data '{"name": "备份", "tags": "prod", "timeout": 3600, "grace": 60}'`
      : ''
  );
  const ping = $derived(info ? `curl ${info.site_root}/ping/<检查项 UUID>` : '');
  const slug = $derived(
    info ? `curl ${info.site_root}/ping/${info.ping_key}/nightly-backups?create=1` : ''
  );

  async function save(next: { name?: string; show_slugs?: boolean }): Promise<void> {
    try {
      const saved = await api.updateProject(next);
      project.set(saved);
      invalidateQuery('checks');
      name = null;
      toast('已保存');
    } catch (e) {
      toast(message(e), 'error');
    }
  }
</script>

{#snippet row(label: string, value?: string, hint?: string)}
  <div class="flex items-baseline gap-2">
    <dt class="w-28 shrink-0 text-xs text-ink-soft">{label}</dt>
    <dd class="flex min-w-0 flex-1 items-baseline gap-2 font-mono text-xs">
      <span class="truncate">{value ?? '…'}</span>
      {#if hint}
        <span class="ml-auto shrink-0 text-[10px] text-ink-soft">{hint}</span>
      {/if}
    </dd>
  </div>
{/snippet}

{#snippet snippet(title: string, code: string)}
  <div>
    <div class="mb-1 text-xs text-ink-soft">{title}</div>
    <div class="flex items-start gap-2">
      <pre
        class="max-h-32 min-w-0 flex-1 overflow-auto rounded-md border border-line bg-canvas px-2 py-1.5 text-[11px]">{code}</pre>
      <CopyButton value={code} />
    </div>
  </div>
{/snippet}

<div class="space-y-4">
  <h1 class="text-base font-semibold">设置</h1>

  <div class="rounded-lg border border-line bg-surface p-4 dark:bg-transparent">
    <h2 class="mb-3 text-sm font-semibold">项目</h2>
    <div class="flex items-center gap-2">
      <Input
        value={draft}
        ariaLabel="项目名称"
        oninput={(e) => (name = e.currentTarget.value)}
        className="max-w-64"
        disabled={!info}
      />
      <Button variant="primary" disabled={!dirty} onclick={() => save({ name: draft.trim() })}>
        保存
      </Button>
    </div>
    <div class="mt-3 flex flex-wrap items-center gap-x-3 gap-y-1">
      <Toggle
        checked={info?.show_slugs ?? false}
        onchange={(next) => save({ show_slugs: next })}
        label="Ping 地址用 slug 形态"
      />
      <span class="text-xs text-ink-soft">
        开启后给出 /ping/&lt;前缀&gt;/&lt;slug&gt;，没有 slug 的检查项仍用 UUID
      </span>
    </div>
  </div>

  <div class="rounded-lg border border-line bg-surface p-4 dark:bg-transparent">
    <h2 class="mb-2 text-sm font-semibold">运行时</h2>
    <p class="mb-3 text-xs text-ink-soft">
      这一版没有登录与用户体系，实例是单项目的，所有限制都来自环境变量；改完重启即可。
    </p>
    <dl class="grid gap-x-6 gap-y-2 text-sm md:grid-cols-2">
      {@render row(
        '检查项数量',
        info
          ? info.max_checks > 0
            ? `${info.check_count} / ${info.max_checks}`
            : String(info.check_count)
          : undefined,
        'FEIXI_MAX_CHECKS'
      )}
      {@render row(
        'Ping 体上限',
        info ? `${info.ping_body_limit} 字节` : undefined,
        'FEIXI_PING_BODY_LIMIT'
      )}
      {@render row(
        'Ping 保留条数',
        info ? String(info.ping_log_limit) : undefined,
        'FEIXI_PING_LOG_LIMIT'
      )}
      {@render row('Slug ping 前缀', info?.ping_key)}
      {@render row('徽章项目 key', info?.badge_key)}
      {@render row('站点地址', info?.site_root, 'FEIXI_SITE_ROOT')}
      {@render row('全量徽章标签', info?.master_badge_label, 'FEIXI_MASTER_BADGE_LABEL')}
    </dl>
  </div>

  <div class="space-y-3 rounded-lg border border-line bg-surface p-4 dark:bg-transparent">
    <h2 class="text-sm font-semibold">接入方式</h2>
    {@render snippet('创建检查项', create)}
    {@render snippet('发送成功信号', ping)}
    {@render snippet('按名称建 slug 地址（首次 ping 自动建档）', slug)}
    <p class="text-xs text-ink-soft">
      失败信号把地址换成 <code>/fail</code>，或带退出码 <code>/&lt;exitstatus&gt;</code>
      ；开始运行用 <code>/start</code>，中间日志用 <code>/log</code>。
    </p>
  </div>
</div>
