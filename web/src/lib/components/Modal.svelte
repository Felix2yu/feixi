<script lang="ts">
  import type { Snippet } from 'svelte';
  import { cx } from '../cx';

  let {
    open,
    title,
    onClose,
    wide = false,
    children
  }: {
    open: boolean;
    title: string;
    onClose: () => void;
    wide?: boolean;
    children: Snippet;
  } = $props();

  let panel = $state<HTMLDivElement | undefined>();
  // Svelte 5 没有 useId：组件脚本按实例执行，随机后缀即可保证 id 不撞车
  const titleId = `feixi-modal-${Math.random().toString(36).slice(2, 10)}`;

  $effect(() => {
    if (!open) return;
    const previous = document.activeElement as HTMLElement | null;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        // onClose 只在回调里读：它每次渲染都是新函数，读进 effect 体会反复重跑
        onClose();
        return;
      }
      // 焦点锁在弹窗里，Tab 不会跑到背后的页面上。
      if (e.key !== 'Tab' || !panel) return;
      const focusable = panel.querySelectorAll<HTMLElement>(
        'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])'
      );
      if (focusable.length === 0) return;
      const first = focusable[0];
      const last = focusable[focusable.length - 1];
      if (e.shiftKey && document.activeElement === first) {
        e.preventDefault();
        last.focus();
      } else if (!e.shiftKey && document.activeElement === last) {
        e.preventDefault();
        first.focus();
      }
    };
    document.addEventListener('keydown', onKey);
    const overflow = document.body.style.overflow;
    document.body.style.overflow = 'hidden';
    panel?.focus();
    return () => {
      document.removeEventListener('keydown', onKey);
      document.body.style.overflow = overflow;
      previous?.focus();
    };
  });
</script>

{#if open}
  <!-- 遮罩是装饰性的指针表面：点空白处关闭，键盘等价操作是 Escape（上方 effect 已处理） -->
  <div
    role="presentation"
    class="fixed inset-0 z-50 flex items-start justify-center overflow-y-auto bg-black/40 p-4 pt-16"
    onmousedown={(e) => {
      // 只响应直接落在遮罩本层的按下：从面板内开始的文本选择拖到遮罩上不误关。
      if (e.target === e.currentTarget) onClose();
    }}
  >
    <div
      bind:this={panel}
      role="dialog"
      aria-modal="true"
      aria-labelledby={titleId}
      tabindex={-1}
      class={cx(
        'w-full rounded-lg border border-line bg-surface shadow-lg outline-none dark:bg-canvas',
        wide ? 'max-w-3xl' : 'max-w-lg'
      )}
    >
      <div class="flex items-center justify-between border-b border-line px-4 py-3">
        <h2 id={titleId} class="text-sm font-semibold">{title}</h2>
        <button onclick={onClose} class="text-ink-soft hover:text-ink" aria-label="关闭">✕</button>
      </div>
      <div class="px-4 py-3">{@render children()}</div>
    </div>
  </div>
{/if}
