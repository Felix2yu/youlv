<script lang="ts">
  import '../index.css';
  import { onMount, setContext } from 'svelte';
  import { page } from '$app/state';
  import { goto } from '$app/navigation';
  import { resolve } from '$app/paths';
  import { api } from '../lib/api';
  import { useAsync, type Async } from '../lib/async.svelte';
  import { go, restoreRoute } from '../lib/nav';
  import { theme } from '../lib/theme.svelte';
  import { registerServiceWorker } from '../lib/pwa';
  import type { Meta } from '../lib/types';
  import BrandMark from '../lib/components/BrandMark.svelte';
  import Spinner from '../lib/components/Spinner.svelte';

  let { children } = $props();

  const NAV = [
    { path: '/timeline', label: '时间轴', icon: 'M4 6h16M4 12h16M4 18h10' },
    { path: '/map', label: '足迹', icon: 'M12 21s7-6.3 7-11a7 7 0 1 0-14 0c0 4.7 7 11 7 11Z' },
    { path: '/places', label: '地点', icon: 'M4 20V9l8-5 8 5v11M9 20v-6h6v6' },
    { path: '/stats', label: '统计', icon: 'M5 19V9m7 10V5m7 14v-7' },
    { path: '/import', label: '导入', icon: 'M12 16V4m0 0L8 8m4-4 4 4M4 20h16' },
    { path: '/settings', label: '设置', icon: 'M12 15a3 3 0 1 0 0-6 3 3 0 0 0 0 6Z' }
  ] as const;

  const meta = useAsync<Meta>(
    () => api.meta(),
    () => []
  );
  // 页面组件（导入/设置/时间轴）经 context 拿同一份 meta 与 reload，
  // 与原 App 下发 props 等价：全应用只取一次，改完数据各自刷新。
  setContext<Async<Meta>>('meta', meta);

  const path = $derived(page.url.pathname);
  const title = $derived(NAV.find((n) => n.path === path)?.label ?? '时间轴');

  // 空库时直接把人带到导入页：一个没有任何数据的足迹应用，
  // 首屏应该是「把数据弄进来」而不是六个空页面。
  $effect(() => {
    const current = path;
    if (current === '/') {
      // 首次进入：恢复上次停着的页面（原 main.tsx 的 restoreRoute 逻辑），
      // 恢复完再由下一轮 effect 判断要不要送去导入页。
      void goto(resolve(restoreRoute()));
      return;
    }
    const m = meta.data;
    if (m && !m.has_data && current !== '/import' && current !== '/settings') {
      void goto(resolve('/import'));
    }
  });

  onMount(() => {
    theme.start();
    registerServiceWorker();
  });
</script>

<div class="flex min-h-screen bg-paper text-ink">
  <!-- 侧栏：桌面常驻，移动设备收成顶部一条 -->
  <aside
    class="sticky top-0 hidden h-screen w-40 shrink-0 flex-col border-r border-line bg-surface px-2 py-3 sm:flex"
  >
    <div class="mb-4 flex items-center gap-2 px-2">
      <span class="grid size-7 place-items-center rounded-md bg-accent text-white">
        <BrandMark class="size-4" />
      </span>
      <span class="text-[14px] font-semibold tracking-wide">游履</span>
    </div>
    <nav class="flex flex-col gap-0.5">
      {#each NAV as n (n.path)}
        <button
          onclick={() => go(n.path)}
          class={`flex items-center gap-2 rounded-md px-2 py-1.5 text-[13px] transition-colors ${
            path === n.path
              ? 'bg-accent-soft font-medium text-accent'
              : 'text-muted hover:bg-raised hover:text-ink'
          }`}
        >
          <svg
            viewBox="0 0 24 24"
            class="size-4 shrink-0"
            fill="none"
            stroke="currentColor"
            stroke-width="1.8"
            stroke-linecap="round"
            stroke-linejoin="round"
          >
            <path d={n.icon} />
          </svg>
          {n.label}
        </button>
      {/each}
    </nav>
    <div class="mt-auto px-2 text-[11px] leading-relaxed text-faint">
      {#if meta.data && meta.data.has_data}
        <div class="tnum">{meta.data.visits.toLocaleString('zh-CN')} 次到访</div>
        <div class="tnum">{meta.data.places.toLocaleString('zh-CN')} 个地点</div>
      {:else}
        <div>还没有数据</div>
      {/if}
    </div>
  </aside>

  <div class="flex min-w-0 flex-1 flex-col">
    <!-- 移动端顶栏 -->
    <header
      class="sticky top-0 z-10 flex items-center gap-2 border-b border-line bg-surface/95 px-3 py-2 backdrop-blur sm:hidden"
    >
      <span class="grid size-6 place-items-center rounded bg-accent text-white">
        <BrandMark class="size-3.5" />
      </span>
      <span class="text-[13px] font-semibold">{title}</span>
      <nav class="ml-auto flex gap-0.5 overflow-x-auto">
        {#each NAV as n (n.path)}
          <button
            onclick={() => go(n.path)}
            class={`shrink-0 rounded px-2 py-1 text-[12px] ${
              path === n.path ? 'bg-accent-soft text-accent' : 'text-muted'
            }`}
          >
            {n.label}
          </button>
        {/each}
      </nav>
    </header>

    <!-- 取不到 meta 时必须有话说：否则侧栏只剩「还没有数据」，
         用户会以为库是空的，而不是令牌没填对。 -->
    {#if meta.error}
      <div
        class="flex items-center gap-2 border-b border-warn/40 bg-warn-soft px-3 py-1.5 text-[12px] text-warn"
      >
        <span class="min-w-0 flex-1 truncate">{meta.error}</span>
        <button onclick={() => meta.reload()} class="shrink-0 underline">重试</button>
      </div>
    {/if}

    <main class="min-w-0 flex-1 px-3 py-3 sm:px-5 sm:py-4">
      {#if meta.loading}
        <div class="py-16">
          <Spinner label="正在读取数据" />
        </div>
      {:else}
        {@render children()}
      {/if}
    </main>
  </div>
</div>
