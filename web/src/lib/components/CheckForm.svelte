<script lang="ts">
  import { goto } from '$app/navigation';
  import { resolve } from '$app/paths';
  import { page } from '$app/state';
  import { ArrowLeft, Save } from '@lucide/svelte';
  import { onMount } from 'svelte';
  import Button from './Button.svelte';
  import Card from './Card.svelte';
  import Field from './Field.svelte';
  import FieldGroup from './FieldGroup.svelte';
  import Input from './Input.svelte';
  import Select from './Select.svelte';
  import Textarea from './Textarea.svelte';
  import Toggle from './Toggle.svelte';
  import { api } from '../api';
  import { cx } from '../cx';
  import { createQuery, invalidateQuery } from '../query.svelte';
  import { statusFeed } from '../statusFeed.svelte';
  import { humanDuration } from '../time';
  import { message, toast } from '../toast.svelte';
  import type { Check, CheckSpec } from '../types';

  const KINDS: Array<'simple' | 'cron'> = ['simple', 'cron'];

  const TIMEOUT_PRESETS: Array<{ label: string; seconds: number }> = [
    { label: '每小时', seconds: 3600 },
    { label: '每 6 小时', seconds: 6 * 3600 },
    { label: '每天', seconds: 24 * 3600 },
    { label: '每 3 天', seconds: 3 * 24 * 3600 },
    { label: '每周', seconds: 7 * 24 * 3600 }
  ];

  const GRACE_PRESETS = [60, 300, 600, 1800, 3600];

  const CRON_FIELDS: Array<{ key: number; label: string; placeholder: string }> = [
    { key: 0, label: '分钟', placeholder: '*' },
    { key: 1, label: '小时', placeholder: '*' },
    { key: 2, label: '日', placeholder: '*' },
    { key: 3, label: '月', placeholder: '*' },
    { key: 4, label: '星期', placeholder: '*' }
  ];

  function localTimeZones(): string[] {
    const supported = (Intl as unknown as { supportedValuesOf?: (k: string) => string[] })
      .supportedValuesOf;
    const list = supported ? supported('timeZone') : [];
    return list.length ? list : ['UTC', 'Asia/Shanghai'];
  }

  // 同一个组件实例会服务 /checks/new 与 /checks/[uuid]/edit 两条路由，
  // 且参数变化不会重挂载（SvelteKit 对同路由换参只更新 page），所以读成派生值。
  const uuid = $derived(page.params.uuid);
  const editing = $derived(!!uuid);

  const existing = createQuery(`check:${page.params.uuid ?? 'new'}`, () => api.check(uuid!), {
    enabled: () => editing
  });
  const channels = createQuery('channels', api.channels);
  const meta = createQuery('meta', api.meta);

  let name = $state('');
  let tags = $state('');
  let desc = $state('');
  let kind = $state<'simple' | 'cron'>('simple');
  let timeout = $state(24 * 3600);
  let grace = $state(3600);
  let schedule = $state('0 2 * * *');
  let tz = $state(Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC');
  let methods = $state<'' | 'POST'>('');
  let manual_resume = $state(false);
  let filter_http_body = $state(false);
  let filter_default_fail = $state(false);
  let start_kw = $state('');
  let success_kw = $state('');
  let failure_kw = $state('');
  let failure_tolerance = $state(0);
  let channelCodes = $state<string[]>([]);
  let mode = $state<'text' | 'grid'>('text');
  let preview = $state<string[]>([]);
  let saving = $state(false);
  let saveError = $state<string | null>(null);

  const scheduleFields = $derived(schedule.trim().split(/\s+/));

  const flapHint = $derived(
    meta.data && meta.data.flap_threshold > 0
      ? `最近 ${humanDuration(meta.data.flap_window_seconds * 1000)}内翻转 ≥ ${meta.data.flap_threshold} 次时自动暂停逐条告警，稳定一个窗口后恢复（FEIXI_FLAP_WINDOW / FEIXI_FLAP_THRESHOLD）`
      : '已通过 FEIXI_FLAP_THRESHOLD=0 关闭'
  );

  onMount(() => () => {
    existing.detach();
    channels.detach();
    meta.detach();
  });

  // 换了检查项（同路由换参，不会重挂载）就把取数重新跑一遍
  let loadedFor: string | undefined = page.params.uuid;
  $effect(() => {
    const id = uuid;
    if (id === loadedFor) return;
    loadedFor = id;
    if (id) void existing.fetch();
  });

  // Fill the form from the server once data arrives, not on every render.
  $effect(() => {
    const c = existing.data;
    const chans = channels.data;
    if (!c) return;
    name = c.name;
    tags = c.tags;
    desc = c.desc;
    kind = c.schedule ? 'cron' : 'simple';
    timeout = c.timeout ?? 24 * 3600;
    grace = c.grace;
    schedule = c.schedule ?? '0 2 * * *';
    tz = c.tz ?? (Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC');
    methods = c.methods === 'POST' ? 'POST' : '';
    manual_resume = c.manual_resume;
    filter_http_body = c.filter_http_body;
    filter_default_fail = c.filter_default_fail;
    start_kw = c.start_kw;
    success_kw = c.success_kw;
    failure_kw = c.failure_kw;
    failure_tolerance = c.failure_tolerance ?? 0;
    channelCodes =
      chans?.channels
        .map((ch) => ch.code)
        .filter((code) => (c.channels || '').split(',').includes(code)) ?? [];
  });

  $effect(() => {
    const k = kind;
    const s = schedule;
    const zone = tz;
    if (k !== 'cron') return;
    const timer = setTimeout(() => {
      api
        .previewSchedule(s, zone)
        .then((r) => (preview = r.next))
        .catch((e: Error) => (preview = [`✗ ${e.message}`]));
    }, 350);
    return () => clearTimeout(timer);
  });

  function setField(index: number, value: string): void {
    const next = [...Array(5)].map((_, i) => scheduleFields[i] ?? '*');
    next[index] = value || '*';
    schedule = next.join(' ');
  }

  function toggleChannel(code: string): void {
    channelCodes = channelCodes.includes(code)
      ? channelCodes.filter((c) => c !== code)
      : [...channelCodes, code];
  }

  async function save(): Promise<void> {
    saving = true;
    saveError = null;
    try {
      const spec: CheckSpec = {
        name,
        tags,
        desc,
        grace,
        methods,
        manual_resume,
        filter_http_body,
        filter_default_fail,
        start_kw,
        success_kw,
        failure_kw,
        failure_tolerance,
        channels: channelCodes.join(',')
      };
      if (kind === 'simple') {
        spec.timeout = timeout;
      } else {
        spec.schedule = schedule;
        spec.tz = tz;
      }
      let created: Check | undefined;
      if (editing) {
        created = await api.updateCheck(uuid!, spec);
      } else {
        // A brand new check gets every existing channel by default.
        if (channelCodes.length === 0) spec.channels = '*';
        created = await api.createCheck(spec);
      }
      invalidateQuery('checks');
      statusFeed.refresh();
      toast(editing ? '已保存' : '检查项已创建');
      goto(resolve(created ? `checks/${created.uuid}` : ''));
    } catch (e) {
      saveError = message(e);
      toast(message(e), 'error');
    } finally {
      saving = false;
    }
  }
</script>

<div class="space-y-4">
  <div class="flex items-center gap-2">
    <a href={resolve(editing ? `checks/${uuid}` : '')}>
      <Button variant="ghost" size="sm">
        <ArrowLeft size={14} /> 返回
      </Button>
    </a>
    <h1 class="text-base font-semibold">{editing ? '编辑检查项' : '新建检查项'}</h1>
  </div>

  <Card className="space-y-3">
    <h2 class="text-sm font-semibold">基本信息</h2>
    <div class="grid gap-3 md:grid-cols-2">
      <Field label="名称">
        <Input bind:value={name} placeholder="夜间备份" />
      </Field>
      <Field label="标签" hint="空格分隔，用于筛选和徽章">
        <Input bind:value={tags} placeholder="prod www" />
      </Field>
    </div>
    <Field label="描述">
      <Textarea rows={2} bind:value={desc} />
    </Field>
  </Card>

  <Card className="space-y-3">
    <h2 class="text-sm font-semibold">周期</h2>
    <div class="flex gap-2">
      {#each KINDS as k (k)}
        <button
          type="button"
          aria-pressed={kind === k}
          onclick={() => (kind = k)}
          class={cx(
            'rounded-md border px-3 py-1 text-sm',
            kind === k ? 'border-ink bg-accent text-accent-ink' : 'border-line text-ink-soft'
          )}
        >
          {k === 'simple' ? '固定间隔' : 'Cron 表达式'}
        </button>
      {/each}
    </div>

    {#if kind === 'simple'}
      <div class="space-y-3">
        <FieldGroup label="期望间隔（超时时间）">
          <div class="flex flex-wrap items-center gap-2">
            {#each TIMEOUT_PRESETS as p (p.seconds)}
              <button
                type="button"
                aria-pressed={timeout === p.seconds}
                onclick={() => (timeout = p.seconds)}
                class={cx(
                  'rounded-md border px-2 py-1 text-xs',
                  timeout === p.seconds
                    ? 'border-ink bg-accent text-accent-ink'
                    : 'border-line text-ink-soft'
                )}
              >
                {p.label}
              </button>
            {/each}
            <Input
              type="number"
              ariaLabel="自定义超时秒数"
              className="w-28!"
              value={timeout}
              oninput={(e) => (timeout = Number(e.currentTarget.value) || 0)}
            />
            <span class="text-xs text-ink-soft">秒</span>
          </div>
        </FieldGroup>
      </div>
    {:else}
      <div class="space-y-3">
        <div class="flex items-center justify-between">
          <span class="text-xs font-medium text-ink-soft">Cron 表达式</span>
          <button
            onclick={() => (mode = mode === 'text' ? 'grid' : 'text')}
            class="text-xs text-ink-soft underline"
          >
            {mode === 'text' ? '改用五段填写' : '改用文本输入'}
          </button>
        </div>
        {#if mode === 'text'}
          <Input
            bind:value={schedule}
            ariaLabel="Cron 表达式"
            className="font-mono"
            placeholder="15 5 * * *"
          />
        {:else}
          <div class="grid grid-cols-5 gap-2">
            {#each CRON_FIELDS as f (f.key)}
              <Field label={f.label}>
                <Input
                  value={scheduleFields[f.key] ?? '*'}
                  oninput={(e) => setField(f.key, e.currentTarget.value)}
                  className="font-mono"
                  placeholder={f.placeholder}
                />
              </Field>
            {/each}
          </div>
        {/if}
        <div class="grid gap-3 md:grid-cols-2">
          <Field label="时区">
            <Select bind:value={tz}>
              {#each localTimeZones() as z (z)}
                <option value={z}>{z}</option>
              {/each}
            </Select>
          </Field>
        </div>
        <div class="rounded-md border border-line bg-canvas px-3 py-2 text-xs">
          <div class="mb-1 font-medium text-ink-soft">接下来会运行在</div>
          {#if preview.length === 0}
            <div class="text-ink-soft">…</div>
          {:else}
            {#each preview as p (p)}
              <div>{p}</div>
            {/each}
          {/if}
        </div>
      </div>
    {/if}

    <FieldGroup label="宽限期" hint="超过期望时间后，再宽限多久才判定宕机">
      <div class="flex flex-wrap items-center gap-2">
        {#each GRACE_PRESETS as g (g)}
          <button
            type="button"
            aria-pressed={grace === g}
            onclick={() => (grace = g)}
            class={cx(
              'rounded-md border px-2 py-1 text-xs',
              grace === g ? 'border-ink bg-accent text-accent-ink' : 'border-line text-ink-soft'
            )}
          >
            {g < 3600 ? `${g / 60} 分钟` : `${g / 3600} 小时`}
          </button>
        {/each}
        <Input
          type="number"
          ariaLabel="自定义宽限秒数"
          className="w-28!"
          value={grace}
          oninput={(e) => (grace = Number(e.currentTarget.value) || 0)}
        />
        <span class="text-xs text-ink-soft">秒</span>
      </div>
    </FieldGroup>
  </Card>

  <Card className="space-y-3">
    <h2 class="text-sm font-semibold">通知渠道</h2>
    {#if channels.isLoading}
      <div class="text-xs text-ink-soft">加载中…</div>
    {/if}
    {#if channels.data && channels.data.channels.length === 0}
      <div class="text-xs text-ink-soft">
        还没有渠道，先去 <a class="underline" href={resolve('channels')}>通知渠道</a> 建一个。
      </div>
    {/if}
    <div class="flex flex-wrap gap-2">
      {#each channels.data?.channels ?? [] as ch (ch.code)}
        <button
          type="button"
          aria-pressed={channelCodes.includes(ch.code)}
          onclick={() => toggleChannel(ch.code)}
          class={cx(
            'rounded-md border px-2.5 py-1 text-xs',
            channelCodes.includes(ch.code)
              ? 'border-up bg-up/10 text-ink'
              : 'border-line text-ink-soft'
          )}
        >
          {#if channelCodes.includes(ch.code)}
            <span aria-hidden="true">✓ </span>
          {/if}
          {ch.name}
        </button>
      {/each}
    </div>
  </Card>

  <Card className="space-y-3">
    <h2 class="text-sm font-semibold">高级</h2>
    <div class="flex flex-col items-start gap-3">
      <Toggle
        checked={methods === 'POST'}
        onchange={(v) => (methods = v ? 'POST' : '')}
        label="只接受 POST 请求（GET 会被记为忽略）"
      />
      <Toggle
        checked={manual_resume}
        onchange={(v) => (manual_resume = v)}
        label="粘性暂停：暂停期间忽略 ping，需手动恢复"
      />
      <Toggle
        checked={filter_http_body}
        onchange={(v) => (filter_http_body = v)}
        label="按请求体关键字判定状态"
      />
      <div class="flex flex-wrap items-center gap-2">
        <span class="text-xs font-medium text-ink-soft">失败容忍次数</span>
        <Input
          type="number"
          min={0}
          max={100}
          ariaLabel="失败容忍次数"
          className="w-24!"
          value={failure_tolerance}
          oninput={(e) => (failure_tolerance = Math.max(0, Number(e.currentTarget.value) || 0))}
        />
        <span class="text-xs text-ink-soft">
          连续收到这么多个失败信号仍不告警，再失败一次才判宕（0 =
          第一次失败即宕机；超时未到信号不受此限）
        </span>
      </div>
      <p class="text-xs text-ink-soft">抖动合并：{flapHint}</p>
    </div>
    {#if filter_http_body}
      <div class="grid gap-3 md:grid-cols-3">
        <Field label="失败关键字">
          <Input bind:value={failure_kw} />
        </Field>
        <Field label="成功关键字">
          <Input bind:value={success_kw} />
        </Field>
        <Field label="开始关键字">
          <Input bind:value={start_kw} />
        </Field>
        <div class="md:col-span-3">
          <Toggle
            checked={filter_default_fail}
            onchange={(v) => (filter_default_fail = v)}
            label="都不匹配时判定为失败"
          />
        </div>
      </div>
    {/if}
  </Card>

  <div class="flex items-center gap-2">
    <Button variant="primary" onclick={save} disabled={saving}>
      <Save size={14} />
      {saving ? '保存中…' : editing ? '保存' : '创建'}
    </Button>
    {#if saveError}
      <span class="text-xs text-down-ink">{saveError}</span>
    {/if}
  </div>
</div>
