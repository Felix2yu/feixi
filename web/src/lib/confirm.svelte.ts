// 统一的二次确认契约：替换散落的 window.confirm——
// 原生弹窗样式不可控、移动端会卡住页面，而且危险操作的默认焦点落在「确定」上，
// 肌肉记忆按回车就会触发一次不可恢复的删除。
// 这是原 lib/confirm.ts（React context）的模块级版本：页面直接
// `if (await confirm({...})) mutate()`，宿主组件 ConfirmHost 挂在根布局里。
export interface ConfirmOptions {
  title: string;
  description?: string;
  confirmLabel?: string;
  cancelLabel?: string;
  /**
   * 删除/清空这类不可逆动作：确认按钮用 danger 样式，初始焦点落在「取消」。
   * 普通操作显式传 false（或省略，默认 false），避免「什么都像要删库」。
   */
  danger?: boolean;
}

class ConfirmStore {
  options = $state<ConfirmOptions | null>(null);

  private resolver: ((ok: boolean) => void) | null = null;

  // 一次只显示一个：后开的确认会把前一个按「取消」结算，避免堆叠后分不清答的是哪个。
  confirm = (next: ConfirmOptions): Promise<boolean> => {
    this.resolver?.(false);
    return new Promise<boolean>((resolve) => {
      this.resolver = resolve;
      this.options = next;
    });
  };

  answer = (ok: boolean): void => {
    this.options = null;
    const resolve = this.resolver;
    this.resolver = null;
    resolve?.(ok);
  };
}

export const confirmStore = new ConfirmStore();

export const confirm = confirmStore.confirm;
