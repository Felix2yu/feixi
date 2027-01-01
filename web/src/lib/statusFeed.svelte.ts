import { fetchStatus } from './api';
import type { StatusFeed } from './types';

// 仪表板的轮询节奏：看着的时候 3 秒，闲置 15 秒，页面切走 1 分钟——
// 与迁移前 useQuery(refetchInterval) 的算法一致。
function interval(active: boolean, visible: boolean): number {
  if (!visible) return 60_000;
  return active ? 3_000 : 15_000;
}

const STALE_TIME = 2_000;
const RETRY_DELAY = 1_000;

class StatusFeedStore {
  feed = $state<StatusFeed | null>(null);
  error = $state<unknown>(null);

  private etag: string | null = null;
  private lastFetch = 0;
  private fetching = false;
  // 节奏只影响下一次取数时机，不参与渲染，普通字段即可
  private active = true;
  private visible = typeof document === 'undefined' ? true : !document.hidden;
  private observers = 0;
  private timer: ReturnType<typeof setTimeout> | null = null;
  private idle: ReturnType<typeof setInterval> | null = null;
  private again = false;

  attach(): void {
    this.observers += 1;
    if (this.observers !== 1) {
      this.maybeFetch();
      return;
    }
    window.addEventListener('pointermove', this.onActivity);
    window.addEventListener('keydown', this.onActivity);
    document.addEventListener('visibilitychange', this.onVisibility);
    window.addEventListener('focus', this.onFocus);
    // 一分钟没有输入就退回慢速轮询；节奏与 react-query 版一致
    this.idle = setInterval(() => {
      this.active = false;
      this.schedule();
    }, 60_000);
    // 卸载时标题被复位成「飞檄」，带着缓存回来要立刻补回去
    if (this.feed?.title) document.title = this.feed.title;
    this.maybeFetch();
  }

  detach(): void {
    this.observers -= 1;
    if (this.observers > 0) return;
    window.removeEventListener('pointermove', this.onActivity);
    window.removeEventListener('keydown', this.onActivity);
    document.removeEventListener('visibilitychange', this.onVisibility);
    window.removeEventListener('focus', this.onFocus);
    if (this.idle !== null) clearInterval(this.idle);
    this.idle = null;
    this.clearTimer();
    document.title = '飞檄';
  }

  /** 对应 invalidateQueries(['status'])：暂停/恢复这类操作后立刻刷新活状态 */
  refresh(): void {
    if (this.observers > 0) void this.tick();
    else this.lastFetch = 0;
  }

  private maybeFetch(): void {
    if (this.lastFetch === 0 || Date.now() - this.lastFetch > STALE_TIME) void this.tick();
    else this.schedule();
  }

  private async tick(): Promise<void> {
    if (this.observers === 0) return;
    if (this.fetching) {
      this.again = true;
      return;
    }
    this.fetching = true;
    try {
      let attempt = 0;
      for (;;) {
        try {
          const result = await fetchStatus(this.etag);
          if (result.feed) {
            this.feed = result.feed;
            if (result.feed.title) document.title = result.feed.title;
          }
          // 304 说明没变化，etag 照记，下一轮可以歇着
          this.etag = result.etag;
          this.error = null;
          break;
        } catch (e) {
          attempt += 1;
          if (attempt > 1) {
            this.error = e;
            break;
          }
          await new Promise((resolve) => setTimeout(resolve, RETRY_DELAY));
        }
      }
    } finally {
      this.fetching = false;
      this.lastFetch = Date.now();
      if (this.again) {
        this.again = false;
        void this.tick();
      } else {
        this.schedule();
      }
    }
  }

  private schedule(): void {
    this.clearTimer();
    if (this.observers === 0) return;
    this.timer = setTimeout(
      () => {
        // refetchIntervalInBackground: false —— 切走时挂起，回来由 focus 重取
        if (document.hidden) {
          this.schedule();
          return;
        }
        void this.tick();
      },
      interval(this.active, this.visible)
    );
  }

  private clearTimer(): void {
    if (this.timer !== null) clearTimeout(this.timer);
    this.timer = null;
  }

  private onActivity = (): void => {
    // 只在真正从闲置翻回活跃时重排：否则每次 pointermove 都会把倒计时推后，
    // 连续移动鼠标反而永远轮不到取数。
    if (this.active) return;
    this.active = true;
    this.schedule();
  };

  private onVisibility = (): void => {
    const next = !document.hidden;
    if (next === this.visible) return;
    this.visible = next;
    this.schedule();
  };

  private onFocus = (): void => {
    if (this.observers === 0 || document.visibilityState === 'hidden') return;
    this.maybeFetch();
  };
}

export const statusFeed = new StatusFeedStore();
