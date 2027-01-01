import js from '@eslint/js';
import prettier from 'eslint-config-prettier';
import svelte from 'eslint-plugin-svelte';
import { defineConfig } from 'eslint/config';
import globals from 'globals';
import ts from 'typescript-eslint';

export default defineConfig(
  // 构建产物与依赖不参与检查：dist/ 是 vite 的真实输出目录，漏掉它会把压缩产物
  // 当源码扫出上千条假错误；.svelte-kit/、.svelte-check/ 是 svelte-kit sync 的生成物；
  // brand/ 是品牌素材（图标源文件），不是源码。
  // 测试文件交给 vitest 跑，不进 lint 口径（本仓测试用 node environment，
  // 与浏览器全局假设不符，强行纳入只会得到一串假阳性）。
  {
    ignores: [
      'dist/',
      'node_modules/',
      'brand/',
      '.svelte-kit/',
      '.svelte-check/',
      '**/*.test.ts',
      '**/*.test.tsx',
      '**/*.spec.ts',
      '**/*.spec.tsx',
      '**/__tests__/**'
    ]
  },
  js.configs.recommended,
  ts.configs.recommended,
  svelte.configs.recommended,
  prettier,
  svelte.configs.prettier,
  {
    languageOptions: { globals: { ...globals.browser, ...globals.node } },
    rules: {
      // 类型由 svelte-check 负责，no-undef 在 TS 项目里会误报全局类型
      'no-undef': 'off',
      // 存量放宽：any 在既有代码里成片存在，一次性改造等于重写前端。
      // 降为 warn 保留可见性，新代码不应再引入。
      '@typescript-eslint/no-explicit-any': 'warn',
      'svelte/prefer-svelte-reactivity': 'warn',
      // `_` 是「有意丢弃」的约定写法（忽略的回调参数）
      '@typescript-eslint/no-unused-vars': [
        'error',
        { argsIgnorePattern: '^_', varsIgnorePattern: '^_', caughtErrors: 'none' }
      ]
    }
  },
  {
    files: ['**/*.svelte', '**/*.svelte.ts', '**/*.svelte.js'],
    languageOptions: {
      parserOptions: {
        extraFileExtensions: ['.svelte'],
        parser: ts.parser
      }
    }
  }
);
