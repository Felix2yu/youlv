/// <reference types="@sveltejs/kit" />

// `virtual:pwa-register` 的类型声明。
// 这里手写而非用 `/// <reference types="vite-plugin-pwa/client" />`：vite-plugin-pwa
// 是本仓的直接依赖，但其 client 类型入口在 pnpm 严格布局下从 svelte-check 的
// 解析路径不一定够得着，手写一份最小声明最稳（舰队 qingye/diarum 同款写法）。
declare module 'virtual:pwa-register' {
  export interface RegisterSWOptions {
    immediate?: boolean;
    onNeedRefresh?: () => void;
    onOfflineReady?: () => void;
    onRegistered?: (registration: ServiceWorkerRegistration | undefined) => void;
    onRegisterError?: (error: unknown) => void;
  }

  export function registerSW(options?: RegisterSWOptions): (reload?: boolean) => Promise<void>;
}
