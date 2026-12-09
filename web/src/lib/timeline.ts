// The "最近 N 天/小时" strip: state changes are events, so the timeline is a set of
// continuous spans whose width is the time spent in that state — not one cell per
// pixel, which reads as "there were 120 pings".

import type { Ping } from './types';

export type TimelineState = 'up' | 'down' | 'late' | null;

export interface TimelineRun {
  state: TimelineState;
  from: number;
  to: number;
}

export interface FlipEvent {
  timestamp: string;
  up: 0 | 1;
}

// 颜色放在 CSS 变量里：浅色底用深一档的颜色保证 3:1，深色底换回亮色。
const palette: Record<string, string> = {
  up: 'var(--color-tl-up)',
  late: 'var(--color-tl-late)',
  down: 'var(--color-tl-down)',
  none: 'var(--color-tl-none)'
};

export function timelineColor(state: TimelineState): string {
  return state ? (palette[state] ?? palette.none) : palette.none;
}

const HOUR = 3600 * 1000;
const DAY = 24 * HOUR;

// 窗口按探测节奏挑：24 小时、7 天、30 天、90 天，取第一个能装下约 20 次探测的。
// 每天跑一次的任务因此看最近 30 天，而不是永远只有一个点在 24 小时里。
const WINDOWS = [DAY, 7 * DAY, 30 * DAY, 90 * DAY];
const TARGET_CYCLES = 20;

export function adaptiveWindow(periodMs: number | null): number {
  if (!periodMs || !Number.isFinite(periodMs) || periodMs <= 0) return DAY;
  const wanted = periodMs * TARGET_CYCLES;
  return WINDOWS.find((w) => w >= wanted) ?? WINDOWS[WINDOWS.length - 1];
}

export function windowLabel(ms: number): string {
  if (ms % DAY === 0) return `${ms / DAY} 天`;
  if (ms % HOUR === 0) return `${ms / HOUR} 小时`;
  return `${Math.round(ms / HOUR)} 小时`;
}

// 探测周期从 ping 记录里量：只取一次运行结束的信号（成功/失败/忽略），
// 跳过 start/log——否则 start 与 success 之间那几分钟会被当成周期。
const RUN_END = new Set<Ping['type']>(['success', 'fail', 'ign']);
const MAX_SAMPLES = 20;

export function observedPeriod(pings: Ping[]): number | null {
  const times = pings
    .filter((p) => RUN_END.has(p.type))
    .map((p) => Date.parse(p.date))
    .filter((t) => !Number.isNaN(t))
    .sort((a, b) => a - b);
  if (times.length < 2) return null;

  const gaps: number[] = [];
  for (let i = 1; i < times.length; i++) {
    const gap = times[i] - times[i - 1];
    if (gap > 0) gaps.push(gap);
  }
  if (gaps.length === 0) return null;
  // 只看最近若干次，避免几个月前的旧节奏拖住窗口。
  const recent = gaps.slice(-MAX_SAMPLES).sort((a, b) => a - b);
  const mid = Math.floor(recent.length / 2);
  return recent.length % 2 === 0 ? (recent[mid - 1] + recent[mid]) / 2 : recent[mid];
}

// buildRuns turns flip events into spans. A flip reports the status it moved TO,
// so the span that follows it carries that status; whatever precedes the oldest
// event in the window is unknown and stays grey.
export function buildRuns(
  flips: FlipEvent[],
  status: string,
  now: number,
  windowMs: number
): TimelineRun[] {
  const start = now - windowMs;
  const events = flips
    .map((f) => ({ at: Date.parse(f.timestamp), up: f.up === 1 }))
    .filter((f) => !Number.isNaN(f.at))
    .sort((a, b) => a.at - b.at);

  if (events.length === 0) {
    const state: TimelineState =
      status === 'down' ? 'down' : status === 'grace' ? 'late' : status === 'up' ? 'up' : null;
    return [{ state, from: start, to: now }];
  }

  const runs: TimelineRun[] = [];
  if (events[0].at > start) {
    runs.push({ state: null, from: start, to: events[0].at });
  }
  for (let i = 0; i < events.length; i++) {
    const from = Math.max(events[i].at, start);
    const to = i + 1 < events.length ? events[i + 1].at : now;
    if (to > from) runs.push({ state: events[i].up ? 'up' : 'down', from, to });
  }
  return runs;
}

export interface TimelineSummary {
  downRuns: number;
  downMs: number;
}

export function summarizeRuns(runs: TimelineRun[]): TimelineSummary {
  let downRuns = 0;
  let downMs = 0;
  for (const r of runs) {
    if (r.state !== 'down') continue;
    downRuns += 1;
    downMs += r.to - r.from;
  }
  return { downRuns, downMs };
}
