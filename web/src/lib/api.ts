import type {
  Channel,
  Check,
  CheckSpec,
  DowntimeRow,
  FlipEvent,
  Meta,
  NotificationRow,
  Ping,
  ProjectInfo,
  StatusFeed,
  StatusPageData,
  StreamEvent
} from './types';
import { ApiError, createHttpClient } from './http-client';

// ApiError 由 web-presets 同步副本统一提供（status/code/message），这里原样转出，
// 页面与测试继续从 './api' 引用。
export { ApiError };

// 传输层（30s 超时、AbortSignal 合并、JSON 容错、统一错误形状）来自同步副本；
// 这里只保留 feixi 自有的错误 envelope（{"error": "..."}）适配与默认 JSON 请求头。
const client = createHttpClient({
  // 旧实现对所有请求（含 GET）都带 Content-Type；单次请求传入的同名头仍可覆盖。
  headers: { 'Content-Type': 'application/json' },
  resolveErrorMessage: ({ json, text, status }) => {
    const errorField = (json as { error?: unknown } | null)?.error;
    if (typeof errorField === 'string' && errorField !== '') return errorField;
    // 纯文本错误（通知器未就绪等）直接可读；截断长度沿用旧实现的 300 字。
    return text.slice(0, 300) || `HTTP ${status}`;
  }
});

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  // 成功归一化用副本的 defaultNormalize：按 content-type 区分 JSON/文本，204/空体 -> undefined。
  return client.request<T>(path, init);
}

const API = '/api/v3';

export const api = {
  checks: () => request<{ checks: Check[] }>(`${API}/checks/`),
  check: (uuid: string) => request<Check>(`${API}/checks/${uuid}`),
  createCheck: (spec: CheckSpec) =>
    request<Check>(`${API}/checks/`, { method: 'POST', body: JSON.stringify(spec) }),
  updateCheck: (uuid: string, spec: CheckSpec) =>
    request<Check>(`${API}/checks/${uuid}`, { method: 'POST', body: JSON.stringify(spec) }),
  deleteCheck: (uuid: string) => request<void>(`${API}/checks/${uuid}`, { method: 'DELETE' }),
  pause: (uuid: string) =>
    request<Check>(`${API}/checks/${uuid}/pause`, { method: 'POST', body: '' }),
  resume: (uuid: string) =>
    request<Check>(`${API}/checks/${uuid}/resume`, { method: 'POST', body: '' }),
  pings: (uuid: string) => request<{ pings: Ping[] }>(`${API}/checks/${uuid}/pings/`),
  pingBody: (uuid: string, n: number) => request<string>(`${API}/checks/${uuid}/pings/${n}/body`),
  flips: (uuid: string, seconds: number) =>
    request<{ flips: FlipEvent[] }>(`${API}/checks/${uuid}/flips/?seconds=${seconds}`),
  channels: () => request<{ channels: Channel[] }>('/front/channels'),
  createChannel: (body: Partial<Channel>) =>
    request<Channel>('/front/channels', { method: 'POST', body: JSON.stringify(body) }),
  updateChannel: (code: string, body: Partial<Channel>) =>
    request<Channel>(`/front/channels/${code}`, { method: 'POST', body: JSON.stringify(body) }),
  deleteChannel: (code: string) => request<void>(`/front/channels/${code}`, { method: 'DELETE' }),
  testChannel: (code: string) =>
    request<string>(`/front/channels/${code}/test`, { method: 'POST', body: '' }),
  status: () => request<StatusFeed>('/front/status'),
  statusPage: (key: string) =>
    request<StatusPageData>(`/front/status-page/${encodeURIComponent(key)}`),
  project: () => request<ProjectInfo>('/front/project'),
  updateProject: (body: { name?: string; show_slugs?: boolean }) =>
    request<ProjectInfo>('/front/project', { method: 'POST', body: JSON.stringify(body) }),
  clearEvents: (uuid: string) =>
    request<string>(`/front/checks/${uuid}/clear-events`, { method: 'POST', body: '' }),
  downtimes: (uuid: string, tz: string) =>
    request<{ downtimes: DowntimeRow[] }>(
      `/front/checks/${uuid}/downtimes?tz=${encodeURIComponent(tz)}`
    ),
  events: (uuid: string) => request<{ events: StreamEvent[] }>(`/front/checks/${uuid}/events`),
  checkStatusText: (uuid: string) =>
    fetch(`/front/checks/${uuid}/status`).then((r) =>
      r.ok
        ? r.text()
        : Promise.reject(new ApiError({ status: r.status, message: `HTTP ${r.status}` }))
    ),
  notifications: () =>
    request<{ notifications: NotificationRow[] }>('/front/notifications?limit=100'),
  retryNotification: (code: string) =>
    request<string>(`/front/notifications/${code}/retry`, { method: 'POST', body: '' }),
  badges: () => request<{ badges: Record<string, Record<string, string>> }>(`${API}/badges/`),
  meta: () => request<Meta>('/front/meta'),
  previewSchedule: (schedule: string, tz: string) =>
    request<{ next: string[] }>('/front/schedule/preview', {
      method: 'POST',
      body: JSON.stringify({ schedule, tz })
    })
};

// Conditional GET so a 300-check dashboard does not re-parse on every tick.
export async function fetchStatus(
  etag: string | null
): Promise<{ feed: StatusFeed | null; etag: string | null }> {
  const resp = await fetch('/front/status', { headers: etag ? { 'If-None-Match': etag } : {} });
  if (resp.status === 304) return { feed: null, etag };
  if (!resp.ok) throw new ApiError({ status: resp.status, message: `HTTP ${resp.status}` });
  return { feed: (await resp.json()) as StatusFeed, etag: resp.headers.get('etag') };
}
