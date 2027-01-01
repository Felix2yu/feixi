<script lang="ts">
  import '../index.css';
  import { onMount } from 'svelte';
  import ConfirmHost from '../lib/components/ConfirmHost.svelte';
  import ToastHost from '../lib/components/ToastHost.svelte';

  let { children } = $props();

  onMount(() => {
    // 只在生产构建注册：dev 下 vite 的产物名每轮都变，留着旧 SW 会让热更新看起来没生效。
    if (!import.meta.env.PROD) return;
    if ('serviceWorker' in navigator) {
      navigator.serviceWorker.register('/sw.js').catch(() => {});
    }
  });
</script>

{@render children()}
<ToastHost />
<ConfirmHost />
