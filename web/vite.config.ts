import adapter from '@sveltejs/adapter-static';
import tailwindcss from '@tailwindcss/vite';
import { sveltekit } from '@sveltejs/kit/vite';
import { vitePreprocess } from '@sveltejs/vite-plugin-svelte';
import { defineConfig } from 'vitest/config';

export default defineConfig({
  plugins: [
    tailwindcss(),
    // SvelteKit 3 起配置统一切入 sveltekit() 插件（svelte.config.js 已移除）
    sveltekit({
      preprocess: vitePreprocess(),
      compilerOptions: {
        // 全局强制 Svelte 5 runes 模式，锁定迁移成果，防止误写遗留语法而不报错
        runes: true
      },
      // 纯 SPA：构建为静态产物，由 Go 单二进制 go:embed 到 internal/web/dist 后同源托管。
      // dist 是 embed 契约的目录名（Makefile 与 CI 的 stage command 都按它拷贝），不要改。
      adapter: adapter({
        pages: 'dist',
        assets: 'dist',
        fallback: 'index.html',
        precompress: false,
        strict: false
      })
    })
  ],
  test: { include: ['src/**/*.test.ts'], environment: 'node' },
  server: {
    port: 5173,
    proxy: {
      '/api': 'http://localhost:8088',
      '/ping': 'http://localhost:8088',
      '/front': 'http://localhost:8088',
      '/badge': 'http://localhost:8088',
      '/b/': 'http://localhost:8088'
    }
  }
});
