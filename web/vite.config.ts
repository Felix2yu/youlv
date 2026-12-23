import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';
import tailwindcss from '@tailwindcss/vite';
import { VitePWA } from 'vite-plugin-pwa';

// 开发模式下把 /api 代理到 Go 服务（默认 :8802）。
// 生产构建产物由 Go 进程直接托管，不需要额外的 Web 服务器。
// 可用 YOULV_API 覆盖后端地址：YOULV_API=http://127.0.0.1:9000 pnpm run dev
const env =
  (globalThis as { process?: { env?: Record<string, string | undefined> } }).process?.env ?? {};

export default defineConfig({
  plugins: [
    react(),
    tailwindcss(),
    VitePWA({
      // manifest 是 public/manifest.webmanifest 静态文件（head 里显式挂 link），
      // 这里只生成 Service Worker 与注册脚本。
      manifest: false,
      registerType: 'autoUpdate',
      workbox: {
        globPatterns: ['**/*.{js,css,html,ico,png,svg,webmanifest,woff,woff2}'],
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
    outDir: 'dist',
    emptyOutDir: true,
    sourcemap: false,
    chunkSizeWarningLimit: 1500
  }
});
