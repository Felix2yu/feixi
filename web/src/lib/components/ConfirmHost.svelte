<script lang="ts">
  import { confirmStore } from '../confirm.svelte';
  import Button from './Button.svelte';
  import Modal from './Modal.svelte';

  // 全站唯一的确认对话框宿主：挂在根布局里，页面直接
  // `if (await confirm({...})) mutate()`（见 lib/confirm.svelte.ts）。
  let cancelEl = $state<HTMLButtonElement | null>(null);
  let okEl = $state<HTMLButtonElement | null>(null);
  const options = $derived(confirmStore.options);

  $effect(() => {
    const current = confirmStore.options;
    if (!current) return;
    // 初始焦点：危险操作落在「取消」上，避免回车误删；普通操作落在「确认」上。
    // Modal 自己会把焦点送到面板，父 effect 后执行，这里再把焦点精确送到按钮。
    const timer = window.setTimeout(() => {
      (current.danger ? cancelEl : okEl)?.focus();
    }, 0);
    return () => window.clearTimeout(timer);
  });
</script>

{#if options}
  <Modal open title={options.title} onClose={() => confirmStore.answer(false)}>
    {#if options.description}
      <p class="text-sm leading-6 text-ink-soft">{options.description}</p>
    {/if}
    <div class="mt-4 flex justify-end gap-2">
      <Button bind:ref={cancelEl} onclick={() => confirmStore.answer(false)}>
        {options.cancelLabel ?? '取消'}
      </Button>
      <Button
        bind:ref={okEl}
        variant={options.danger ? 'danger' : 'primary'}
        onclick={() => confirmStore.answer(true)}
      >
        {options.confirmLabel ?? '确认'}
      </Button>
    </div>
  </Modal>
{/if}
