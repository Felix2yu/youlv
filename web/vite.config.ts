import adapter from '@sveltejs/adapter-static';
import { sveltekit } from '@sveltejs/kit/vite';
import { vitePreprocess } from '@sveltejs/vite-plugin-svelte';
import tailwindcss from '@tailwindcss/vite';
import { VitePWA } from 'vite-plugin-pwa';
import { defineConfig } from 'vite';

// SvelteKit adapter-static 在 vite 构建收尾阶段才写出 index.html，
// VitePWA 生成 precache 清单时 .svelte-kit/output/client 里还没有它；
// 若不显式补进清单，SW 顶层的 createHandlerBoundToURL('index.html') 会抛
// non-precached-url，导致整个 SW 安装失败、离线完全不可用。
const BUILD_REVISION = Date.now().toString();

// 开发模式下把 /api 代理到 Go 服务（默认 :8802）。
// 生产构建产物由 Go 进程直接托管，不需要额外的 Web 服务器。
// 可用 YOULV_API 覆盖后端地址：YOULV_API=http://127.0.0.1:9000 pnpm run dev
const env =
  (globalThis as { process?: { env?: Record<string, string | undefined> } }).process?.env ?? {};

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
      // fallback 接住深链刷新（Go 侧 Handler 也会对未知路径回退 index.html）。
      adapter: adapter({
        pages: 'dist',
        assets: 'dist',
        fallback: 'index.html',
        precompress: false,
        strict: false
      })
    }),
    ...VitePWA({
      // manifest 是 static/manifest.webmanifest 静态文件（head 里显式挂 link），
      // 这里只生成 Service Worker。
      manifest: false,
      registerType: 'autoUpdate',
      // sw.js 必须落进 kit 的 client 产物目录，才能被 adapter-static 一并复制进 dist/
      outDir: '.svelte-kit/output/client',
      // SvelteKit 3 不再走 transformIndexHtml，插件的自动注册脚本注入不生效；
      // 注册交给 src/lib/pwa.ts（调 virtual:pwa-register）。
      injectRegister: false,
      workbox: {
        globDirectory: '.svelte-kit/output/client',
        globPatterns: ['**/*.{js,css,html,ico,png,svg,webmanifest,woff,woff2}'],
        // adapter-static 产出的根入口 HTML 不在 client 目录中，必须显式补入预缓存，
        // 否则离线导航（与 SW 初始化）都会失败。
        additionalManifestEntries: [{ url: '/index.html', revision: BUILD_REVISION }],
        navigateFallback: '/index.html',
        navigateFallbackDenylist: [/^\/api\//, /^\/healthz$/],
        cleanupOutdatedCaches: true,
        clientsClaim: true,
        skipWaiting: true,
        runtimeCaching: [
          {
            // 只读数据接口：离线回退到上次缓存的响应（5 秒拿不到网络就退回）
            urlPattern: ({ url, request }) =>
              url.pathname.startsWith('/api/') &&
              request.method === 'GET' &&
              !url.pathname.endsWith('.csv'),
            handler: 'NetworkFirst',
            options: {
              cacheName: 'youlv-api',
              networkTimeoutSeconds: 5,
              expiration: { maxEntries: 200, maxAgeSeconds: 60 * 60 * 24 * 7 },
              cacheableResponse: { statuses: [200] }
            }
          }
        ]
      },
      devOptions: { enabled: false }
    })
  ],
  server: {
    port: 5173,
    strictPort: false,
    proxy: {
      '/api': {
        target: env.YOULV_API || 'http://127.0.0.1:8802',
        changeOrigin: true
      }
    }
  },
  build: {
    sourcemap: false,
    chunkSizeWarningLimit: 1500
  }
});
