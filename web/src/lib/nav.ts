import { goto } from '$app/navigation';
import { resolve } from '$app/paths';

// 极简路径导航：路径与查询串就是路由的唯一真源（SvelteKit 文件路由）。
//
// 不引路由库的原因保持不变：这是个单页自托管应用，页面只有六个，
// 文件路由 + goto 已经够用，深链刷新由 adapter-static 的 fallback 接住。

const ROUTE_KEY = 'youlv.route';

/** 应用内全部路径（与 src/routes 一一对应），供 resolve 做类型校验。 */
export type AppPath = '/' | '/timeline' | '/places' | '/map' | '/import' | '/settings' | '/stats';

/** 导航到 path（可带查询串），并把这次去向记下来，供下次进入时恢复。 */
export function go(path: AppPath, query?: Record<string, string | number | undefined>): void {
  let target: AppPath | `${AppPath}?${string}` = path;
  if (query) {
    const sp = new URLSearchParams();
    for (const [k, v] of Object.entries(query)) {
      if (v !== undefined && v !== '') sp.set(k, String(v));
    }
    const qs = sp.toString();
    if (qs) target = `${path}?${qs}` as `${AppPath}?${string}`;
  }
  try {
    localStorage.setItem(ROUTE_KEY, target);
  } catch {
    // 隐私模式下写不了就算了，不影响导航
  }
  void goto(resolve(target));
}

/** 首次进入（停在根路径）时恢复上次的页面，否则落到时间轴。 */
export function restoreRoute(): AppPath | `${AppPath}?${string}` {
  try {
    const saved = localStorage.getItem(ROUTE_KEY);
    if (saved) {
      // 旧版 hash 路由存的是 '#/timeline' 这种带 # 的值，兼容读取。
      const path = saved.startsWith('#') ? saved.slice(1) : saved;
      if (path.startsWith('/')) return path as AppPath | `${AppPath}?${string}`;
    }
  } catch {
    // 忽略
  }
  return '/timeline';
}
