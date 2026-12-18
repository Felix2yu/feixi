import { AlertTriangle, CheckCircle2, Info, XCircle, type LucideIcon } from 'lucide-react';
import type { ReactNode } from 'react';
import { cx } from './ui';

// 行内横幅：用于页面主体内需要留在屏幕上的语义提示（查询失败、降级说明等）。
// 与 Toast 的分工：Toast 是操作后的瞬时反馈（4s 自动消失），Banner 是页面状态，
// 不自动消失。色调与 feixi token 对齐：成功=up、错误=down、警示用内置 amber。
export type BannerTone = 'error' | 'success' | 'warning' | 'info';

const TONE_CLASS: Record<BannerTone, string> = {
  error: 'border-down/40 bg-down/10 text-down-ink',
  success: 'border-up/40 bg-up/10 text-up-ink',
  warning: 'border-amber-500/40 bg-amber-500/10 text-amber-700 dark:text-amber-400',
  info: 'border-line bg-surface text-ink-soft'
};

const TONE_ICON: Record<BannerTone, LucideIcon> = {
  error: XCircle,
  success: CheckCircle2,
  warning: AlertTriangle,
  info: Info
};

export function Banner({
  tone = 'info',
  title,
  children,
  className
}: {
  tone?: BannerTone;
  title?: string;
  children?: ReactNode;
  className?: string;
}) {
  const Icon = TONE_ICON[tone];
  return (
    <div
      role={tone === 'error' ? 'alert' : 'status'}
      className={cx(
        'flex items-start gap-2.5 rounded-lg border px-3.5 py-2.5 text-sm',
        TONE_CLASS[tone],
        className
      )}
    >
      <Icon size={16} className="mt-0.5 shrink-0" aria-hidden="true" />
      <div className="min-w-0">
        {title ? <p className="font-medium">{title}</p> : null}
        {children ? (
          <div className={cx('leading-6', title ? 'mt-0.5 text-xs opacity-90' : undefined)}>
            {children}
          </div>
        ) : null}
      </div>
    </div>
  );
}
