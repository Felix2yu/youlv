<script lang="ts">
  import { monthCN, shiftMonth } from '../format';
  import Button from './Button.svelte';

  /** 月历热力图。格子颜色深浅表示当天到访次数。 */
  let {
    month,
    counts,
    max,
    active,
    onPick
  }: {
    month: string;
    counts: Record<string, number>;
    max: number;
    active: string;
    onPick: (d: string) => void;
  } = $props();

  // 派生而不是顶层语句：month 是 prop，翻月时组件不重挂载，写死在初始化里会停在旧月份。
  const cells = $derived.by(() => {
    const [y, m] = month.split('-').map(Number);
    const lead = new Date(y, m - 1, 1).getDay();
    const daysInMonth = new Date(y, m, 0).getDate();
    return [
      ...Array.from({ length: lead }, () => null),
      ...Array.from({ length: daysInMonth }, (_, i) => `${month}-${String(i + 1).padStart(2, '0')}`)
    ];
  });

  const view = $derived(
    cells.map((d, i) => {
      const n = d ? (counts[d] ?? 0) : 0;
      const alpha = n === 0 ? 0 : 0.2 + (n / max) * 0.8;
      return { key: d ?? `e${i}`, date: d, n, alpha };
    })
  );
</script>

<div>
  <div class="mb-1 grid grid-cols-7 gap-1 text-center text-[11px] text-faint">
    {#each ['日', '一', '二', '三', '四', '五', '六'] as d (d)}
      <div>{d}</div>
    {/each}
  </div>
  <div class="grid grid-cols-7 gap-1">
    {#each view as c (c.key)}
      {#if !c.date}
        <div></div>
      {:else}
        <button
          onclick={() => {
            if (c.date) onPick(c.date);
          }}
          title={`${c.date}：${c.n} 次到访`}
          class={`tnum grid aspect-square place-items-center rounded text-[11px] transition-colors ${c.date === active ? 'ring-1 ring-accent' : ''} ${c.n === 0 ? 'text-faint hover:bg-raised' : 'text-white'}`}
          style={c.n > 0
            ? `background-color: color-mix(in srgb, var(--color-accent) ${c.alpha * 100}%, transparent)`
            : undefined}
        >
          {Number(c.date.slice(-2))}
        </button>
      {/if}
    {/each}
  </div>
  <div class="mt-2 flex items-center justify-between text-[11px] text-faint">
    <Button size="sm" variant="plain" onclick={() => onPick(`${shiftMonth(month, -1)}-01`)}>
      {monthCN(shiftMonth(month, -1))}
    </Button>
    <Button size="sm" variant="plain" onclick={() => onPick(`${shiftMonth(month, 1)}-01`)}>
      {monthCN(shiftMonth(month, 1))}
    </Button>
  </div>
</div>
