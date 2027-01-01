import { untrack } from 'svelte';

/**
 * 取数小工具（原 React useAsync 的 Svelte 5 版）：负责 loading / error / 竞态。
 *
 * 竞态不能不管：翻月比取数快时，先发的请求可能后到，把新月份的数据盖掉。
 * 这里用 alive 标志丢弃过期响应，比 AbortController 更省事（GET 请求断掉也浪费）。
 *
 * loading 是**派生值**而不是 effect 里 set 出来的状态：把 deps 序列化成 key，
 * 「当前 key 还没有结果」即「正在加载」。这样依赖一变化 loading 立刻为真，
 * 不必等 effect 跑完才亮。副作用只在 promise 回调里写状态，
 * effect 体内不做同步状态写入。
 *
 * deps 是个函数：在 $derived 里调用，读到的响应式值自动成为依赖（对应 React 的
 * deps 数组）。fn 只在 effect 里经 untrack 调用——React 的 deps 数组本来就不追踪
 * 闭包里的读取，这里必须等价还原，否则 fn 每读一个 $state（如拖动中的 view）
 * 就会让请求重发。
 *
 * deps 必须是 JSON 稳定的原始值（字符串/数字/布尔）。现有调用点都满足；
 * 将来要传对象，请先稳定成 id 之类的标量。
 */

export type Async<T> = {
  readonly data: T | null;
  readonly error: string | null;
  readonly loading: boolean;
  reload: () => void;
};

export function useAsync<T>(fn: () => Promise<T>, deps: () => unknown[]): Async<T> {
  let data = $state<T | null>(null);
  let error = $state<string | null>(null);
  // 上一次完成加载时对应的 key；dataKey === key 才认这份 data/error
  let dataKey = $state<string | null>(null);
  let nonce = $state(0);

  const key = $derived(JSON.stringify(deps()));
  // reload 的触发器：进 effect 依赖但不进 key（reload 不该把 loading 顶成 true）
  const trigger = $derived(`${key}:${nonce}`);

  $effect(() => {
    const k = key;
    const _t = trigger;
    let alive = true;
    untrack(() => {
      fn()
        .then((d) => {
          if (alive) {
            data = d;
            error = null;
            dataKey = k;
          }
        })
        .catch((e: unknown) => {
          if (alive) {
            data = null;
            error = e instanceof Error ? e.message : String(e);
            dataKey = k;
          }
        });
    });
    return () => {
      alive = false;
    };
  });

  const loading = $derived(dataKey !== key);
  const currentError = $derived(dataKey === key ? error : null);

  return {
    get data() {
      return data;
    },
    get error() {
      return currentError;
    },
    get loading() {
      return loading;
    },
    reload: () => {
      nonce++;
    }
  };
}
