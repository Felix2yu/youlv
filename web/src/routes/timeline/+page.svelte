<script lang="ts">
  import { page } from '$app/state';
  import { getContext } from 'svelte';
  import { api } from '../../lib/api';
  import { useAsync, type Async } from '../../lib/async.svelte';
  import { dateCN, monthCN, shiftDate, today } from '../../lib/format';
  import { go } from '../../lib/nav';
  import type { Meta, Trip, Visit } from '../../lib/types';
  import Button from '../../lib/components/Button.svelte';
  import Card from '../../lib/components/Card.svelte';
  import Empty from '../../lib/components/Empty.svelte';
  import ErrorBox from '../../lib/components/ErrorBox.svelte';
  import ManualEntry from '../../lib/components/ManualEntry.svelte';
  import MonthGrid from '../../lib/components/MonthGrid.svelte';
  import SectionTitle from '../../lib/components/SectionTitle.svelte';
  import Spinner from '../../lib/components/Spinner.svelte';
  import TripRow from '../../lib/components/TripRow.svelte';
  import VisitDrawer from '../../lib/components/VisitDrawer.svelte';
  import VisitRow from '../../lib/components/VisitRow.svelte';

  type Mode = 'day' | 'month' | 'search';

  const meta = getContext<Async<Meta>>('meta');

  // 查询串是深链入口（?date= / ?visit= / 搜索条件），首帧从 URL 读一次；
  // 之后的翻日、开抽屉、提交搜索由本地状态 + go() 双写（与原 hash 版一致）。
  const initial = page.url.searchParams;
  let mode = $state<Mode>(initial.get('q') ? 'search' : 'day');
  let date = $state(initial.get('date') || today());
  let manualOpen = $state(false);
  const month = $derived(date.slice(0, 7));

  // 搜索条件分「输入中」与「已提交」两份：输入框每敲一个字都发一次请求
  // 会在慢网下打出成吨无用流量，提交后才查。
  let q = $state(initial.get('q') || '');
  let activity = $state(initial.get('activity') || '');
  let from = $state(initial.get('from') || '');
  let to = $state(initial.get('to') || '');
  let applied = $state({
    q: initial.get('q') || '',
    activity: initial.get('activity') || '',
    from: initial.get('from') || '',
    to: initial.get('to') || ''
  });

  const initialVisit = initial.get('visit');
  let visitId = $state<number | null>(
    initialVisit && Number(initialVisit) > 0 ? Number(initialVisit) : null
  );

  const day = useAsync(
    () => api.timelineDay(date),
    () => [date]
  );
  // 交通段单独取：时间轴的「这段路怎么走的」全在 trips 里，
  // 之前后端根本没有读端点，界面也就只能显示一串孤立的停留。
  const dayTrips = useAsync(
    () => api.trips({ from: date, to: date }),
    () => [date]
  );
  const buckets = useAsync(
    () => api.timelineMonth(month),
    () => [month]
  );
  const activities = useAsync(
    () => api.activities(),
    () => []
  );
  const results = useAsync(
    () =>
      api.timelineRange({
        q: applied.q,
        activity: applied.activity,
        from: applied.from,
        to: applied.to,
        limit: 200
      }),
    () => [applied.q, applied.activity, applied.from, applied.to]
  );

  function jump(d: string) {
    date = d;
    go('/timeline', { date: d });
  }

  const maxCount = $derived(Math.max(1, ...(buckets.data ?? []).map((b) => b.count)));
  const counts = $derived(
    Object.fromEntries((buckets.data ?? []).map((b) => [b.date, b.count] as const))
  );

  function openVisit(id: number) {
    visitId = id;
    go('/timeline', { date, visit: id });
  }

  function closeVisit() {
    visitId = null;
    go('/timeline', { date });
  }

  // 手动录入或删改之后，当天列表、当月热力图、侧栏计数都会变。
  function refresh() {
    day.reload();
    dayTrips.reload();
    buckets.reload();
    results.reload();
    meta.reload();
  }

  function submitSearch() {
    const next = { q, activity, from, to };
    applied = next;
    mode = 'search';
    go('/timeline', { q: next.q, activity: next.activity, from: next.from, to: next.to });
  }

  // 一天的时间轴：停留与路程按时间穿插，而不是两串各自排。
  const dayItems = $derived.by(() => {
    const all: ({ at: number; kind: 'visit'; v: Visit } | { at: number; kind: 'trip'; t: Trip })[] =
      [
        ...(day.data ?? []).map((v) => ({ at: v.arrived_at, kind: 'visit' as const, v })),
        ...(dayTrips.data?.items ?? []).map((t) => ({ at: t.from_at, kind: 'trip' as const, t }))
      ];
    return all.sort((a, b) => a.at - b.at);
  });
</script>

{#snippet monthAside()}
  <span class="tnum">{(buckets.data ?? []).reduce((a, b) => a + b.count, 0)} 次到访</span>
{/snippet}

{#snippet resultsAside()}
  <span class="tnum">{(results.data?.items ?? []).length} 条</span>
{/snippet}

{#snippet dayAside()}
  <span class="tnum">
    {(day.data ?? []).length} 条
    {(dayTrips.data?.items ?? []).length > 0
      ? ` · ${(dayTrips.data?.items ?? []).length} 段路程`
      : ''}
  </span>
{/snippet}

<div class="mx-auto flex max-w-3xl flex-col gap-3">
  <div class="flex flex-wrap items-center gap-2">
    <Button size="sm" variant="plain" onclick={() => jump(shiftDate(date, -1))} title="前一天">
      ←
    </Button>
    <input
      type="date"
      value={date}
      onchange={(e) => {
        if (e.currentTarget.value) jump(e.currentTarget.value);
      }}
      class="h-7 rounded-md border border-line-strong bg-surface px-2 text-[13px] text-ink"
    />
    <Button
      size="sm"
      variant="plain"
      onclick={() => jump(shiftDate(date, 1))}
      title="后一天"
      disabled={date >= today()}
    >
      →
    </Button>
    <Button
      size="sm"
      variant={mode === 'day' ? 'primary' : 'ghost'}
      onclick={() => {
        mode = 'day';
        go('/timeline', { date });
      }}
    >
      当天
    </Button>
    <Button
      size="sm"
      variant={mode === 'month' ? 'primary' : 'ghost'}
      onclick={() => {
        mode = 'month';
        go('/timeline', { date });
      }}
    >
      整月
    </Button>
    <Button
      size="sm"
      variant={mode === 'search' ? 'primary' : 'ghost'}
      onclick={() => (mode = 'search')}
    >
      搜索
    </Button>
    <span class="ml-auto hidden text-[12px] text-faint sm:inline">{dateCN(date)}</span>
    <!-- eslint-disable svelte/no-navigation-without-resolve -- 后端导出端点，不是 Kit 路由 -->
    <a
      href={api.exportVisitsUrl(
        mode === 'search'
          ? { from: applied.from || undefined, to: applied.to || undefined }
          : { from: date, to: date }
      )}
      download
      class="inline-flex h-7 items-center rounded-md border border-line-strong bg-surface px-2 text-[12px] font-medium text-ink transition-colors hover:bg-raised"
      title="把当前范围的到访导出成 CSV（含两套坐标）"
    >
      导出
    </a>
    <!-- eslint-enable svelte/no-navigation-without-resolve -->
    <Button size="sm" variant="primary" onclick={() => (manualOpen = true)}>记一笔</Button>
  </div>

  {#if mode === 'month'}
    <Card>
      <SectionTitle aside={monthAside}>{monthCN(month)}</SectionTitle>
      {#if buckets.loading}
        <Spinner />
      {:else if buckets.error}
        <ErrorBox>{buckets.error}</ErrorBox>
      {:else}
        <MonthGrid {month} {counts} max={maxCount} active={date} onPick={jump} />
      {/if}
    </Card>
  {/if}

  {#if mode === 'search'}
    <Card>
      <SectionTitle>搜索到访</SectionTitle>
      <div class="flex flex-wrap items-center gap-2">
        <input
          bind:value={q}
          onkeydown={(e) => {
            if (e.key === 'Enter') submitSearch();
          }}
          placeholder="地点、备注或标签"
          class="h-8 min-w-0 flex-1 rounded-md border border-line-strong bg-surface px-2 text-[13px] placeholder:text-faint"
        />
        <select
          bind:value={activity}
          class="h-8 rounded-md border border-line-strong bg-surface px-2 text-[12px]"
        >
          <option value="">全部活动</option>
          {#each activities.data ?? [] as a (a.name)}
            <option value={a.name}>{a.name}</option>
          {/each}
        </select>
        <input
          type="date"
          value={from}
          onchange={(e) => (from = e.currentTarget.value)}
          class="h-8 rounded-md border border-line-strong bg-surface px-2 text-[12px]"
        />
        <span class="text-[12px] text-faint">至</span>
        <input
          type="date"
          value={to}
          onchange={(e) => (to = e.currentTarget.value)}
          class="h-8 rounded-md border border-line-strong bg-surface px-2 text-[12px]"
        />
        <Button variant="primary" onclick={submitSearch}>搜索</Button>
      </div>
    </Card>
  {/if}

  {#if mode === 'search'}
    <Card padded={false}>
      <div class="border-b border-line px-3 py-2">
        <SectionTitle aside={resultsAside}>搜索结果</SectionTitle>
      </div>
      {#if results.loading}
        <div class="p-3">
          <Spinner />
        </div>
      {:else if results.error}
        <div class="p-3">
          <ErrorBox>{results.error}</ErrorBox>
        </div>
      {:else if (results.data?.items ?? []).length === 0}
        <Empty hint="换个关键词，或清掉筛选条件。">没有匹配的到访</Empty>
      {:else}
        <ul>
          {#each results.data?.items ?? [] as v (v.id)}
            <VisitRow {v} onOpen={openVisit} showDate />
          {/each}
        </ul>
      {/if}
    </Card>
  {:else}
    <Card padded={false}>
      <div class="border-b border-line px-3 py-2">
        <SectionTitle aside={dayAside}>{dateCN(date)}</SectionTitle>
      </div>
      {#if day.loading}
        <div class="p-3">
          <Spinner />
        </div>
      {:else if day.error}
        <div class="p-3">
          <ErrorBox>{day.error}</ErrorBox>
        </div>
      {:else if (day.data ?? []).length === 0 && (dayTrips.data?.items ?? []).length === 0}
        <Empty
          hint="换个日期试试，或者先导入 Rond 导出的数据；临时想补一条可以直接点右上角「记一笔」。"
        >
          这一天还没有记录
        </Empty>
      {:else}
        <ul>
          {#each dayItems as it (it.kind === 'visit' ? `v${it.v.id}` : `t${it.t.id}`)}
            {#if it.kind === 'visit'}
              <VisitRow v={it.v} onOpen={openVisit} />
            {:else}
              <TripRow t={it.t} />
            {/if}
          {/each}
        </ul>
      {/if}
    </Card>
  {/if}

  <VisitDrawer id={visitId} onClose={closeVisit} onChanged={refresh} />

  {#if manualOpen}
    <ManualEntry
      activities={activities.data ?? []}
      defaultDate={date}
      onClose={() => (manualOpen = false)}
      onDone={() => {
        manualOpen = false;
        refresh();
      }}
    />
  {/if}
</div>
