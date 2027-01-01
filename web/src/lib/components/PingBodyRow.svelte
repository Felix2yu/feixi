<script lang="ts">
  import { onMount } from 'svelte';
  import { api } from '../api';
  import { createQuery } from '../query.svelte';

  let { uuid, n }: { uuid: string; n: number } = $props();

  // 查询键取挂载时的初值即可：本行只在 {#if openBody === p.n} 打开时创建，
  // uuid/n 在存活期内不会变；用立即执行取值，避免 state_referenced_locally。
  const key = (() => `ping-body:${uuid}:${n}`)();
  const body = createQuery(key, () => api.pingBody(uuid, n));
  onMount(() => () => body.detach());
</script>

<tr>
  <td colspan="9" class="bg-canvas px-2 py-2">
    {#if body.isLoading}
      <span class="text-xs text-ink-soft">读取中…</span>
    {:else}
      <pre class="max-h-48 overflow-auto text-[11px] whitespace-pre-wrap">{body.data ||
          '（空）'}</pre>
    {/if}
  </td>
</tr>
