import { describe, expect, it } from 'vitest';
import {
  adaptiveWindow,
  buildRuns,
  observedPeriod,
  summarizeRuns,
  timelineColor,
  windowLabel
} from './timeline';
import type { Ping } from './types';

const DAY = 24 * 3600 * 1000;
const now = Date.UTC(2026, 9, 11, 12, 0, 0);
const at = (hoursAgo: number) => new Date(now - hoursAgo * 3600_000).toISOString();

describe('buildRuns', () => {
  it('没有事件时整段就是一种状态', () => {
    const runs = buildRuns([], 'up', now, DAY);
    expect(runs).toHaveLength(1);
    expect(runs[0].state).toBe('up');
    expect(runs[0].to - runs[0].from).toBe(DAY);
  });

  it('新建与暂停没有历史可画，留灰', () => {
    expect(buildRuns([], 'new', now, DAY)[0].state).toBeNull();
    expect(buildRuns([], 'paused', now, DAY)[0].state).toBeNull();
  });

  it('三段：事件之前无记录，之后按事件指示的状态铺满', () => {
    const runs = buildRuns(
      [
        { timestamp: at(6), up: 0 },
        { timestamp: at(3), up: 1 }
      ],
      'up',
      now,
      DAY
    );
    expect(runs.map((r) => r.state)).toEqual([null, 'down', 'up']);
    // 事件前 18 小时无记录，宕机 3 小时，恢复 3 小时
    expect(runs[0].to - runs[0].from).toBe(18 * 3600_000);
    expect(runs[1].to - runs[1].from).toBe(3 * 3600_000);
    expect(runs[2].to - runs[2].from).toBe(3 * 3600_000);
  });

  it('事件顺序乱序也要按时间排', () => {
    const runs = buildRuns(
      [
        { timestamp: at(3), up: 1 },
        { timestamp: at(6), up: 0 }
      ],
      'up',
      now,
      DAY
    );
    expect(runs.map((r) => r.state)).toEqual([null, 'down', 'up']);
  });

  it('窗口之外的事件把起点夹到窗口左边界，不留灰头', () => {
    const runs = buildRuns([{ timestamp: at(30), up: 0 }], 'down', now, DAY);
    expect(runs).toHaveLength(1);
    expect(runs[0].state).toBe('down');
    expect(runs[0].to - runs[0].from).toBe(DAY);
  });

  it('时间戳解析不了的直接丢掉，不产生零宽段', () => {
    const runs = buildRuns(
      [
        { timestamp: 'not-a-date', up: 1 },
        { timestamp: at(2), up: 0 }
      ],
      'down',
      now,
      DAY
    );
    expect(runs.map((r) => r.state)).toEqual([null, 'down']);
    expect(runs.every((r) => r.to > r.from)).toBe(true);
  });

  it('颜色走 CSS 变量，深色模式才能换一档', () => {
    expect(timelineColor('up')).toBe('var(--color-tl-up)');
    expect(timelineColor('down')).toBe('var(--color-tl-down)');
    expect(timelineColor('late')).toBe('var(--color-tl-late)');
    expect(timelineColor(null)).toBe('var(--color-tl-none)');
  });
});

const ping = (type: Ping['type'], hoursAgo: number): Ping =>
  ({
    type,
    date: new Date(now - hoursAgo * 3600_000).toISOString(),
    n: 0,
    scheme: 'https',
    remote_addr: '',
    method: 'GET',
    ua: '',
    rid: null,
    body_url: null
  }) as Ping;

describe('adaptiveWindow', () => {
  it('没有周期时退回 24 小时', () => {
    expect(adaptiveWindow(null)).toBe(DAY);
    expect(adaptiveWindow(0)).toBe(DAY);
    expect(windowLabel(DAY)).toBe('1 天');
  });

  it('每天一次的任务看最近 30 天', () => {
    expect(adaptiveWindow(DAY)).toBe(30 * DAY);
    expect(windowLabel(adaptiveWindow(DAY))).toBe('30 天');
  });

  it('高频任务仍保持 24 小时，周任务最多 90 天', () => {
    expect(adaptiveWindow(5 * 60_000)).toBe(DAY);
    expect(adaptiveWindow(6 * 3600_000)).toBe(7 * DAY);
    expect(adaptiveWindow(7 * DAY)).toBe(90 * DAY);
  });
});

describe('observedPeriod', () => {
  it('按一次运行的结束信号量周期，忽略 start/log', () => {
    const pings = [
      ping('success', 24),
      ping('start', 24.05),
      ping('success', 48),
      ping('start', 48.05),
      ping('success', 72)
    ];
    expect(observedPeriod(pings)).toBe(DAY);
  });

  it('失败也算一次运行结束，仍能量出周期', () => {
    const pings = [ping('fail', 0), ping('success', 24), ping('fail', 48)];
    expect(observedPeriod(pings)).toBe(DAY);
  });

  it('不足两次运行就返回 null', () => {
    expect(observedPeriod([])).toBeNull();
    expect(observedPeriod([ping('success', 1)])).toBeNull();
  });
});

describe('summarizeRuns', () => {
  it('统计宕机段数与总时长', () => {
    const runs = [
      { state: 'up', from: 0, to: 10 },
      { state: 'down', from: 10, to: 25 },
      { state: null, from: 25, to: 30 }
    ] as const;
    expect(summarizeRuns([...runs])).toEqual({ downRuns: 1, downMs: 15 });
  });
});
