<script lang="ts">
  import { api } from '../api';
  import { humanDuration } from '../time';
  import type { Channel } from '../types';
  import { message, toast } from '../toast.svelte';
  import Button from './Button.svelte';
  import Field from './Field.svelte';
  import Input from './Input.svelte';
  import Modal from './Modal.svelte';
  import Textarea from './Textarea.svelte';
  import Toggle from './Toggle.svelte';

  let {
    open,
    channel,
    schemas,
    nagPeriod,
    onClose,
    onSaved
  }: {
    open: boolean;
    channel: Channel | null;
    schemas: string[];
    nagPeriod: number;
    onClose: () => void;
    onSaved: () => void;
  } = $props();

  // 三种 scheme 的示例占位：含换行，不能直接写进模板属性（no-useless-mustaches）
  const URL_PLACEHOLDER =
    'tgram://bottoken/chatid\nmailto://user:pass@gmail.com\njson://hooks.example.com/feixi?:check=$NAME&:status=$STATUS';

  let name = $state('');
  let urls = $state('');
  let up = $state(false);
  let down = $state(true);
  let nag = $state(false);
  let error = $state('');
  let saving = $state(false);
  let seed = $state<string | null>(null);

  // 打开不同渠道时重新灌一遍字段（原 React 版在渲染期做同一件事）。
  // 只按 code 判重：渠道列表重取会换对象身份，但不该把正在编辑的内容冲掉。
  $effect(() => {
    if (!open) {
      seed = null;
      return;
    }
    const key = channel?.code ?? 'new';
    if (seed === key) return;
    seed = key;
    name = channel?.name ?? '';
    urls = (channel?.urls ?? []).join('\n');
    up = channel?.up ?? false;
    down = channel?.down ?? true;
    nag = channel?.nag ?? false;
    error = '';
  });

  async function save(): Promise<void> {
    saving = true;
    try {
      const body = {
        name,
        urls: urls
          .split('\n')
          .map((s) => s.trim())
          .filter(Boolean),
        up,
        down,
        nag: nagPeriod > 0 ? nag : false
      };
      if (channel) await api.updateChannel(channel.code, body);
      else await api.createChannel(body);
      toast(channel ? '渠道已更新' : '渠道已创建');
      onSaved();
    } catch (e) {
      error = message(e);
    } finally {
      saving = false;
    }
  }
</script>

<Modal {open} title={channel ? '编辑渠道' : '新建渠道'} {onClose} wide>
  <div class="space-y-3">
    <Field label="名称">
      <Input bind:value={name} placeholder="Telegram 群组" />
    </Field>
    <Field
      label="Apprise URL（每行一个）"
      hint="同一渠道内的所有 URL 都会收到通知。?:字段=$NAME 之类的写法可以把变量塞进请求体，?-字段 进查询串，?+字段 进 header。"
    >
      <Textarea rows={5} bind:value={urls} placeholder={URL_PLACEHOLDER} />
    </Field>
    <div class="max-h-28 overflow-y-auto rounded-md border border-line bg-canvas p-2">
      <div class="mb-1 text-[11px] text-ink-soft">
        本进程支持的 {schemas.length} 个 scheme（点击填入）
      </div>
      <div class="flex flex-wrap gap-1">
        {#each schemas as s (s)}
          <button
            onclick={() =>
              (urls = `${urls}${urls.endsWith('\n') || urls === '' ? '' : '\n'}${s}://`)}
            class="rounded bg-surface px-1.5 py-0.5 font-mono text-[11px] hover:bg-line"
          >
            {s}
          </button>
        {/each}
      </div>
    </div>
    <div class="flex flex-wrap gap-4">
      <Toggle checked={down} onchange={(v) => (down = v)} label="宕机时通知" />
      <Toggle checked={up} onchange={(v) => (up = v)} label="恢复时通知" />
      {#if nagPeriod > 0}
        <Toggle
          checked={nag}
          onchange={(v) => (nag = v)}
          label={`宕机未恢复时每 ${humanDuration(nagPeriod * 1000)} 催促`}
        />
      {:else}
        <span class="self-center text-[11px] text-ink-soft">
          重复催促未启用：设置环境变量 FEIXI_NAG_PERIOD（如 30m、1h）后可按渠道开启
        </span>
      {/if}
    </div>
    {#if error}
      <div class="text-xs text-down-ink">{error}</div>
    {/if}
    <div class="flex justify-end gap-2">
      <Button onclick={onClose}>取消</Button>
      <Button variant="primary" onclick={save} disabled={saving}>保存</Button>
    </div>
  </div>
</Modal>
