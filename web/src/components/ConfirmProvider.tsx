import { useCallback, useEffect, useRef, useState, type ReactNode } from 'react';
import { ConfirmContext, type ConfirmFn, type ConfirmOptions } from '../lib/confirm';
import { Button, Modal } from './ui';

// 全站唯一的确认对话框宿主：挂在 main.tsx 的 Provider 树里，
// 任意组件 const confirm = useConfirm() 后 `if (await confirm({...})) mutate()`。
// 一次只显示一个：后开的确认会把前一个按「取消」结算，避免堆叠后分不清答的是哪个。
export function ConfirmProvider({ children }: { children: ReactNode }) {
  const [options, setOptions] = useState<ConfirmOptions | null>(null);
  const resolverRef = useRef<((ok: boolean) => void) | null>(null);
  const cancelRef = useRef<HTMLButtonElement | null>(null);
  const okRef = useRef<HTMLButtonElement | null>(null);

  const confirm = useCallback<ConfirmFn>((next) => {
    resolverRef.current?.(false);
    return new Promise<boolean>((resolve) => {
      resolverRef.current = resolve;
      setOptions(next);
    });
  }, []);

  const answer = useCallback((ok: boolean) => {
    setOptions(null);
    const resolve = resolverRef.current;
    resolverRef.current = null;
    resolve?.(ok);
  }, []);

  // 初始焦点：危险操作落在「取消」上，避免回车误删；普通操作落在「确认」上。
  // Modal 自己会把焦点送到面板，父 effect 后执行，这里再把焦点精确送到按钮。
  useEffect(() => {
    if (!options) return;
    const timer = window.setTimeout(() => {
      (options.danger ? cancelRef.current : okRef.current)?.focus();
    }, 0);
    return () => window.clearTimeout(timer);
  }, [options]);

  return (
    <ConfirmContext.Provider value={confirm}>
      {children}
      {options ? (
        <Modal open title={options.title} onClose={() => answer(false)}>
          {options.description ? (
            <p className="text-sm leading-6 text-ink-soft">{options.description}</p>
          ) : null}
          <div className="mt-4 flex justify-end gap-2">
            <Button ref={cancelRef} onClick={() => answer(false)}>
              {options.cancelLabel ?? '取消'}
            </Button>
            <Button
              ref={okRef}
              variant={options.danger ? 'danger' : 'primary'}
              onClick={() => answer(true)}
            >
              {options.confirmLabel ?? '确认'}
            </Button>
          </div>
        </Modal>
      ) : null}
    </ConfirmContext.Provider>
  );
}
