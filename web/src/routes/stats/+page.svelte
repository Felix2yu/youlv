<script lang="ts">
  import { api } from '../../lib/api';
  import { useAsync } from '../../lib/async.svelte';
  import { durH, num } from '../../lib/format';
  import { go } from '../../lib/nav';
  import type { ActivityStat, CityStat, HourStat, ModeStat, Overview } from '../../lib/types';
  import Bar from '../../lib/components/Bar.svelte';
  import Card from '../../lib/components/Card.svelte';
  import Dot from '../../lib/components/Dot.svelte';
  import ErrorBox from '../../lib/components/ErrorBox.svelte';
  import SectionTitle from '../../lib/components/SectionTitle.svelte';
  import Spinner from '../../lib/components/Spinner.svelte';

  const overview = useAsync<Overview>(
    () => api.overview(),
    () => []
  );
  const acts = useAsync<ActivityStat[]>(
    () => api.statsActivities(),
    () => []
  );
  const cities = useAsync<CityStat[]>(
    () => api.statsCities(),
    () => []
  );
  const commute = useAsync<ModeStat[]>(
    () => api.statsCommute(),
    () => []
  );
  const hourly = useAsync<HourStat[]>(
    () => api.statsHourly(),
    () => []
  );
  const tags = useAsync(
    () => api.tags(50),
    () => []
  );

  const loading = $derived(
    overview.loading || acts.loading || cities.loading || commute.loading || hourly.loading
  );
  const err = $derived(
    overview.error ?? acts.error ?? cities.error ?? commute.error ?? hourly.error ?? null
  );

  const ov = $derived(overview.data);

  const tagMax = $derived(Math.max(1, ...(tags.data ?? []).map((i) => i.count)));
  const actMax = $derived(Math.max(1, ...(acts.data ?? []).map((i) => i.duration_s)));
  const actTotal = $derived((acts.data ?? []).reduce((a, b) => a + b.duration_s, 0));
  const cityMax = $derived(Math.max(1, ...(cities.data ?? []).map((i) => i.duration_s)));
  const commuteMax = $derived(Math.max(1, ...(commute.data ?? []).map((i) => i.duration_s)));

  // 时段热力：横轴 24 小时，纵轴周一到周日（后端 dow：0=周日）。
  // 把周日挪到最后，符合中文日历的习惯排法
  const hourRows = [1, 2, 3, 4, 5, 6, 0];
  const hourNames = ['一', '二', '三', '四', '五', '六', '日'];
  const hourMax = $derived(Math.max(1, ...(hourly.data ?? []).map((i) => i.n)));
  const hourCells = $derived.by(() => {
    // 派生内每次求值新建的临时结构，用普通对象即可，不需要响应式集合。
    const grid: Record<string, number> = {};
    for (const h of hourly.data ?? []) grid[`${h.dow}-${h.hour}`] = h.n;
    return hourRows.map((dow) => {
      const row: { n: number; bg: string }[] = [];
      for (let h = 0; h < 24; h++) {
        const n = grid[`${dow}-${h}`] ?? 0;
        const a = n === 0 ? 0 : 0.12 + (n / hourMax) * 0.88;
        row.push({
          n,
          bg:
            n === 0
              ? 'var(--color-raised)'
              : `color-mix(in srgb, var(--color-accent) ${(a * 100).toFixed(0)}%, transparent)`
        });
      }
      return row;
    });
  });
</script>

{#snippet tagAside()}
  <span class="tnum">{(tags.data ?? []).length} 个标签</span>
{/snippet}

{#snippet actAside()}
  <span class="tnum">共 {durH(actTotal)}</span>
{/snippet}

{#snippet cityAside()}
  <span class="tnum">{(cities.data ?? []).length} 座</span>
{/snippet}

{#snippet commuteAside()}
  <span class="tnum">{(commute.data ?? []).length} 种</span>
{/snippet}

{#snippet hourAside()}
  <span class="tnum">峰值 {hourMax} 次</span>
{/snippet}

<div class="mx-auto flex max-w-4xl flex-col gap-3">
  {#if err}<ErrorBox>{err}</ErrorBox>{/if}
  {#if loading}
    <Card>
      <Spinner label="正在汇总" />
    </Card>
  {:else}
    {#if ov}
      <div class="grid grid-cols-2 gap-2 sm:grid-cols-3 lg:grid-cols-6">
        {#each [{ label: '到访', value: num(ov.visits), unit: '次' }, { label: '地点', value: num(ov.places), unit: '个' }, { label: '有记录的天', value: num(ov.days), unit: '天' }, { label: '累计停留', value: durH(ov.total_duration_s), unit: '' }, { label: '城市', value: num(ov.cities), unit: '个' }, { label: '交通', value: num(ov.trips), unit: '段' }] as c (c.label)}
          <div class="rounded-[var(--radius-card)] border border-line bg-surface px-2.5 py-2">
            <div class="text-[11px] text-faint">{c.label}</div>
            <div class="tnum text-[17px] leading-tight font-semibold">
              {c.value}
              {#if c.unit}
                <span class="ml-0.5 text-[11px] font-normal text-muted">{c.unit}</span>
              {/if}
            </div>
          </div>
        {/each}
      </div>
    {/if}

    {#if acts.data?.length}
      <Card>
        <SectionTitle aside={actAside}>时间都花在哪</SectionTitle>
        <ul class="flex flex-col gap-1.5">
          {#each acts.data as i (i.name)}
            <li class="flex items-center gap-2">
              <Dot color={i.color} />
              <span class="w-16 shrink-0 truncate text-[12px]">{i.name}</span>
              <div class="min-w-0 flex-1">
                <Bar value={i.duration_s} max={actMax} color={i.color} />
              </div>
              <span class="tnum w-20 shrink-0 text-right text-[12px] text-muted">
                {durH(i.duration_s)}
              </span>
              <span class="tnum w-12 shrink-0 text-right text-[11px] text-faint">{i.count} 次</span>
            </li>
          {/each}
        </ul>
      </Card>
    {/if}

    {#if cities.data?.length}
      <Card>
        <SectionTitle aside={cityAside}>城市护照</SectionTitle>
        <ul class="flex flex-col gap-1.5">
          {#each cities.data.slice(0, 30) as c (`${c.province}-${c.city}`)}
            <li class="flex items-center gap-2">
              <span class="w-20 shrink-0 truncate text-[12px]">{c.city}</span>
              <div class="min-w-0 flex-1">
                <Bar value={c.duration_s} max={cityMax} />
              </div>
              <span class="tnum w-20 shrink-0 text-right text-[12px] text-muted">
                {durH(c.duration_s)}
              </span>
              <span class="tnum w-14 shrink-0 text-right text-[11px] leading-tight text-faint">
                {c.places} 地
                <br />
                {c.visits} 次
              </span>
            </li>
          {/each}
        </ul>
        {#if cities.data.length > 30}
          <div class="mt-2 text-[11px] text-faint">只显示停留最久的 30 座城市</div>
        {/if}
      </Card>
    {/if}

    {#if commute.data?.length}
      <Card>
        <SectionTitle aside={commuteAside}>怎么去的</SectionTitle>
        <ul class="flex flex-col gap-1.5">
          {#each commute.data as m (m.mode)}
            <li class="flex items-center gap-2">
              <span class="w-16 shrink-0 truncate text-[12px]">{m.mode}</span>
              <div class="min-w-0 flex-1">
                <Bar value={m.duration_s} max={commuteMax} />
              </div>
              <span class="tnum w-20 shrink-0 text-right text-[12px] text-muted">
                {durH(m.duration_s)}
              </span>
              <span class="tnum w-12 shrink-0 text-right text-[11px] text-faint">{m.count} 段</span>
            </li>
          {/each}
        </ul>
      </Card>
    {/if}

    {#if tags.data?.length}
      <Card>
        <SectionTitle aside={tagAside}>标签</SectionTitle>
        <ul class="flex flex-col gap-1">
          {#each tags.data as t (t.id)}
            <li>
              <button
                onclick={() => go('/timeline', { q: t.name })}
                class="flex w-full items-center gap-2 rounded px-1 py-0.5 text-left transition-colors hover:bg-raised"
                title={`搜索「${t.name}」的到访`}
              >
                <Dot color={t.color} />
                <span class="w-16 shrink-0 truncate text-[12px]">{t.name}</span>
                <div class="min-w-0 flex-1">
                  <Bar value={t.count} max={tagMax} color={t.color} />
                </div>
                <span class="tnum w-14 shrink-0 text-right text-[12px] text-muted">
                  {t.count} 次
                </span>
              </button>
            </li>
          {/each}
        </ul>
      </Card>
    {/if}

    {#if hourly.data?.length}
      <Card>
        <SectionTitle aside={hourAside}>什么时候在外面</SectionTitle>
        <div class="overflow-x-auto">
          <div class="min-w-[520px]">
            <div class="mb-0.5 flex gap-px pl-6">
              {#each Array.from({ length: 24 }, (_, h) => h) as h (h)}
                <div class="flex-1 text-center text-[9px] text-faint">{h % 3 === 0 ? h : ''}</div>
              {/each}
            </div>
            {#each hourCells as row, ri (ri)}
              <div class="flex items-center gap-px">
                <div class="w-6 shrink-0 text-[10px] text-faint">{hourNames[ri]}</div>
                {#each row as c, h (h)}
                  <div
                    title={`周${hourNames[ri]} ${h}:00 — ${c.n} 次`}
                    class="h-4 flex-1 rounded-[2px]"
                    style={`background-color: ${c.bg}`}
                  ></div>
                {/each}
              </div>
            {/each}
          </div>
        </div>
      </Card>
    {/if}
  {/if}
</div>
