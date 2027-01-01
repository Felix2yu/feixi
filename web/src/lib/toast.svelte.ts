export type ToastKind = 'ok' | 'error';

interface ToastItem {
  id: number;
  text: string;
  kind: ToastKind;
}

// 全站唯一的 toast 出口：原 ToastContext 的模块级版本，页面直接 `toast('已保存')`。
// 4 秒自动消失，与迁移前一致。
class ToastStore {
  items = $state<ToastItem[]>([]);

  push = (text: string, kind: ToastKind = 'ok'): void => {
    const id = Date.now() + Math.random();
    this.items = [...this.items, { id, text, kind }];
    setTimeout(() => {
      this.items = this.items.filter((t) => t.id !== id);
    }, 4000);
  };
}

export const toastStore = new ToastStore();

export const toast = toastStore.push;

/** 取错误提示文案：页面 catch 里的统一口径 */
export function message(error: unknown): string {
  return error instanceof Error ? error.message : String(error);
}
