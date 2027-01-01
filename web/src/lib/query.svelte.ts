// react-query 的最小替代：同一 key 共享一份数据、挂载取数、staleTime 后重取、
// interval 轮询、窗口聚焦重取、失败重试一次。语义对齐原 main.tsx 里 QueryClient
// 的默认值（staleTime 2s、refetchOnWindowFocus、retry 1、refetchIntervalInBackground false）。

import { SvelteMap } from 'svelte/reactivity';

export type QueryOptions = {
  /** false 时不取数（对应 react-query 的 enabled），每次取数前重新求值 */
  enabled?: () => boolean;
  /** 轮询间隔（毫秒），返回 null 表示不轮询；每次取数完成后重新求值 */
  interval?: () => number | null;
  /** 窗口重获焦点且数据过期时重取，默认 true */
  refetchOnFocus?: boolean;
};

const STALE_TIME = 2_000;
const RETRIES = 1;
const RETRY_DELAY = 1_000;

// 注册表用 SvelteMap：.svelte.ts 模块级 Map 会触发 prefer-svelte-reactivity，
// 且 invalidateQuery 可能在响应式上下文里读它；API 与 Map 完全兼容。
const registry = new SvelteMap<string, Query<unknown>>();

const sleep = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms));

export class Query<T> {
  data = $state<T | undefined>(undefined);
  error = $state<unknown>(undefined);
  /** 还没有一次取数落定（成功或最终失败），对应 react-query 的 isLoading */
  isLoading = $state(true);
  isError = $state(false);

  private fn: () => Promise<T>;
  private opts: QueryOptions;
  private observers = 0;
  private lastFetch = 0;
  private fetching = false;
  /** 取数进行中又来一次请求：落地后补跑一次，别把这次刷新丢掉 */
  private again = false;
  private timer: ReturnType<typeof setTimeout> | null = null;

  constructor(fn: () => Promise<T>, opts: QueryOptions) {
    this.fn = fn;
    this.opts = opts;
  }

  /** 组件重挂载时换上自己的闭包；数据留在注册表里继续复用 */
  rebind(fn: () => Promise<T>, opts: QueryOptions): void {
    this.fn = fn;
    this.opts = opts;
  }

  attach(): void {
    this.observers += 1;
    if (this.observers === 1) {
      if (this.opts.refetchOnFocus !== false) {
        window.addEventListener('focus', this.onFocus);
        document.addEventListener('visibilitychange', this.onFocus);
      }
      this.maybeRefetch();
      this.schedule();
    } else {
      this.maybeRefetch();
    }
  }

  detach(): void {
    this.observers -= 1;
    if (this.observers > 0) return;
    window.removeEventListener('focus', this.onFocus);
    document.removeEventListener('visibilitychange', this.onFocus);
    this.clearTimer();
  }

  /** 对应 invalidateQueries：有组件在用就立刻重取，否则标成过期等下次挂载 */
  invalidate(): void {
    if (this.observers > 0) void this.fetch();
    else this.lastFetch = 0;
  }

  /** 对应 setQueryData */
  set(value: T): void {
    this.data = value;
    this.lastFetch = Date.now();
  }

  fetch = async (): Promise<void> => {
    if (!this.enabled()) return;
    if (this.fetching) {
      this.again = true;
      return;
    }
    this.fetching = true;
    try {
      let attempt = 0;
      for (;;) {
        try {
          this.data = await this.fn();
          this.error = undefined;
          this.isError = false;
          break;
        } catch (e) {
          attempt += 1;
          // retry: 1 —— 组件已卸载就不再重试，别把请求打进没人看的地方
          if (attempt > RETRIES || this.observers === 0) {
            this.error = e;
            this.isError = true;
            break;
          }
          await sleep(RETRY_DELAY);
        }
      }
    } finally {
      this.fetching = false;
      this.isLoading = false;
      this.lastFetch = Date.now();
      if (this.again) {
        this.again = false;
        void this.fetch();
      } else {
        this.schedule();
      }
    }
  };

  private enabled(): boolean {
    return this.opts.enabled?.() ?? true;
  }

  private maybeRefetch(): void {
    if (!this.enabled()) return;
    if (this.lastFetch === 0 || Date.now() - this.lastFetch > STALE_TIME) void this.fetch();
  }

  private schedule(): void {
    this.clearTimer();
    if (this.observers === 0) return;
    const ms = this.opts.interval?.() ?? null;
    if (ms == null) return;
    this.timer = setTimeout(() => {
      // refetchIntervalInBackground: false —— 页面切走时挂起，回来由 focus 重取
      if (document.hidden) {
        this.schedule();
        return;
      }
      void this.fetch();
    }, ms);
  }

  private clearTimer(): void {
    if (this.timer !== null) clearTimeout(this.timer);
    this.timer = null;
  }

  private onFocus = (): void => {
    if (this.observers === 0 || document.visibilityState === 'hidden') return;
    this.maybeRefetch();
  };
}

export function createQuery<T>(
  key: string,
  fn: () => Promise<T>,
  opts: QueryOptions = {}
): Query<T> {
  let q = registry.get(key) as Query<T> | undefined;
  if (q) {
    q.rebind(fn, opts);
  } else {
    q = new Query<T>(fn, opts);
    registry.set(key, q as Query<unknown>);
  }
  q.attach();
  return q;
}

export function invalidateQuery(key: string): void {
  registry.get(key)?.invalidate();
}
