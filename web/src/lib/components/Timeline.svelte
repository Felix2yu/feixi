<script lang="ts">
  import { humanDuration } from '../time';
  import {
    buildRuns,
    summarizeRuns,
    timelineColor,
    windowLabel,
    type FlipEvent
  } from '../timeline';

  let {
    flips,
    status,
    windowMs,
    now
  }: {
    flips: FlipEvent[];
    status: string;
    windowMs: number;
    /** 由页面按事件流轮询的节拍喂进来，时间轴才不会把「现在」冻在挂载那一刻 */
    now: number;
  } = $props();

  // Timeline renders the window as continuous spans: one block per state, width
  // proportional to how long it lasted. Rasterising it into fixed cells made three
  // real transitions look like a hundred events.
  const runs = $derived(buildRuns(flips, status, now, windowMs));
  const { downRuns, downMs } = $derived.by(() => summarizeRuns(runs));
  const summary = $derived(
    downRuns ? `${downRuns} 段宕机，共 ${humanDuration(downMs)}` : '窗口内没有宕机记录'
  );

  function labelFor(state: string | null): string {
    return state === 'up'
      ? '正常'
      : state === 'down'
        ? '宕机'
        : state === 'late'
          ? '延迟'
          : '无记录';
  }
</script>

<div class="space-y-1.5">
  <div
    role="img"
    aria-label="最近 {windowLabel(windowMs)}的状态：{summary}"
    class="flex h-8 items-stretch overflow-hidden rounded"
  >
    {#each runs as r, i (i)}
      <span
        class="min-w-0.5"
        title="{labelFor(r.state)} · {humanDuration(r.to - r.from)}"
        style="background: {timelineColor(r.state)}; flex-grow: {(r.to - r.from) / windowMs}"
      ></span>
    {/each}
  </div>
  <div
    class="flex flex-wrap items-center justify-between gap-x-3 gap-y-1 text-[11px] text-ink-soft"
  >
    <span>{summary}</span>
    <span class="flex items-center gap-2">
      <span class="inline-flex items-center gap-1">
        <span class="h-2 w-2 rounded-sm" style="background: var(--color-tl-up)" aria-hidden="true"
        ></span>
        正常
      </span>
      <span class="inline-flex items-center gap-1">
        <span class="h-2 w-2 rounded-sm" style="background: var(--color-tl-late)" aria-hidden="true"
        ></span>
        延迟
      </span>
      <span class="inline-flex items-center gap-1">
        <span class="h-2 w-2 rounded-sm" style="background: var(--color-tl-down)" aria-hidden="true"
        ></span>
        宕机
      </span>
      <span class="inline-flex items-center gap-1">
        <span class="h-2 w-2 rounded-sm" style="background: var(--color-tl-none)" aria-hidden="true"
        ></span>
        无记录
      </span>
    </span>
  </div>
</div>
