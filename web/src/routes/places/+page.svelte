<script lang="ts">
  import { api } from '../../lib/api';
  import { useAsync } from '../../lib/async.svelte';
  import { md, num } from '../../lib/format';
  import { go } from '../../lib/nav';
  import type { Place, PlaceStats } from '../../lib/types';
  import Badge from '../../lib/components/Badge.svelte';
  import Card from '../../lib/components/Card.svelte';
  import Empty from '../../lib/components/Empty.svelte';
  import ErrorBox from '../../lib/components/ErrorBox.svelte';
  import PlaceDrawer from '../../lib/components/PlaceDrawer.svelte';
  import SectionTitle from '../../lib/components/SectionTitle.svelte';
  import Spinner from '../../lib/components/Spinner.svelte';

  const SORTS = [
    ['visit_count', '到访次数'],
    ['last', '最近到访'],
    ['name', '名称']
  ] as const;

  let q = $state('');
  let sort = $state<string>('visit_count');
  let onlyCoord = $state(false);
  let offset = $state(0);
  let placeId = $state<number | null>(null);
  const limit = 100;

  const res = useAsync(
    () => api.places({ q, sort, has_coord: onlyCoord, limit, offset }),
    () => [q, sort, onlyCoord, offset]
  );
  const stats = useAsync(
    () => api.placesStats(),
    () => []
  );

  const addrOf = (p: Place) => [p.city, p.district, p.street].filter(Boolean).join(' ');

  const page = $derived(Math.floor(offset / limit) + 1);
  const pages = $derived(Math.max(1, Math.ceil((res.data?.total ?? 0) / limit)));
</script>

{#snippet countAside()}
  <span class="tnum">{num(res.data?.total ?? 0)} 个</span>
{/snippet}

<!-- 地点库概览。
     「仅引用」那格是重点：这些地点只是被别人提到过（到访、交通、天气里出现过），
     没有自己的坐标，因此不出现在足迹地图上。补一份地点记录就能升级。 -->
{#snippet PlaceOverview(s: PlaceStats)}
  <div class="grid grid-cols-2 gap-2 sm:grid-cols-4">
    {#each [{ label: '全部地点', value: num(s.total), warn: false }, { label: '有坐标', value: num(s.with_coord), warn: false }, { label: '仅引用', value: num(s.stubs), warn: s.stubs > 0 }, { label: '城市', value: num(s.cities), warn: false }] as c (c.label)}
      <div class="rounded-[var(--radius-card)] border border-line bg-surface px-2.5 py-2">
        <div class="text-[11px] text-faint">{c.label}</div>
        <div
          class={`tnum text-[17px] leading-tight font-semibold ${c.warn ? 'text-warn' : 'text-ink'}`}
        >
          {c.value}
        </div>
      </div>
    {/each}
  </div>
{/snippet}

<div class="mx-auto flex max-w-4xl flex-col gap-3">
  {#if stats.data}{@render PlaceOverview(stats.data)}{/if}
  <Card>
    <div class="flex flex-wrap items-center gap-2">
      <input
        bind:value={q}
        oninput={() => (offset = 0)}
        placeholder="搜地点名、城市、地址"
        class="h-8 min-w-0 flex-1 rounded-md border border-line-strong bg-surface px-2 text-[13px] placeholder:text-faint"
      />
      <select
        bind:value={sort}
        onchange={() => (offset = 0)}
        class="h-8 rounded-md border border-line-strong bg-surface px-2 text-[12px]"
      >
        {#each SORTS as [v, label] (v)}
          <option value={v}>按{label}</option>
        {/each}
      </select>
      <label class="flex cursor-pointer items-center gap-1.5 text-[12px] text-muted">
        <input
          type="checkbox"
          bind:checked={onlyCoord}
          onchange={() => (offset = 0)}
          class="size-3.5 accent-[var(--color-accent)]"
        />
        只看有坐标
      </label>
    </div>
  </Card>

  <Card padded={false}>
    <div class="border-b border-line px-3 py-2">
      <SectionTitle aside={countAside}>地点库</SectionTitle>
    </div>
    {#if res.loading}
      <div class="p-3">
        <Spinner />
      </div>
    {:else if res.error}
      <div class="p-3">
        <ErrorBox>{res.error}</ErrorBox>
      </div>
    {:else if (res.data?.items ?? []).length === 0}
      <Empty hint="导入地点记录后，这里会列出所有去过的地方。">没有匹配的地点</Empty>
    {:else}
      <ul>
        {#each res.data?.items ?? [] as p (p.id)}
          <li class="border-b border-line last:border-0">
            <button
              onclick={() => (placeId = p.id)}
              class="flex w-full items-center gap-2 px-3 py-2 text-left transition-colors hover:bg-raised"
            >
              <div class="min-w-0 flex-1">
                <div class="flex min-w-0 items-center gap-1.5">
                  <span class="truncate text-[13px] font-medium">{p.display_name}</span>
                  {#if p.is_stub}
                    <Badge
                      tone="warn"
                      title="这个地点只在到访/交通/天气里被提到，没有独立登记过坐标"
                    >
                      仅引用
                    </Badge>
                  {/if}
                </div>
                {#if addrOf(p)}
                  <div class="truncate text-[11px] text-faint">{addrOf(p)}</div>
                {/if}
              </div>
              <div class="shrink-0 text-right">
                <div class="tnum text-[13px]">{p.visit_count} 次</div>
                {#if p.last_visit_at}
                  <div class="tnum text-[11px] text-faint">{md(p.last_visit_at)}</div>
                {:else}
                  <div class="text-[11px] text-faint">未到访</div>
                {/if}
              </div>
              <div class="hidden w-24 shrink-0 text-right text-[11px] text-muted sm:block">
                {#if p.lat != null}
                  <span class="tnum">
                    {p.lat.toFixed(4)}, {p.lon?.toFixed(4)}
                  </span>
                {:else}
                  <span class="text-faint">无坐标</span>
                {/if}
              </div>
            </button>
          </li>
        {/each}
      </ul>
      {#if pages > 1}
        <div
          class="flex items-center justify-between gap-2 border-t border-line px-3 py-2 text-[12px]"
        >
          <button
            disabled={offset === 0}
            onclick={() => (offset = Math.max(0, offset - limit))}
            class="rounded border border-line-strong px-2 py-0.5 text-muted disabled:opacity-40"
          >
            上一页
          </button>
          <span class="tnum text-faint">{page} / {pages}</span>
          <button
            disabled={offset + limit >= (res.data?.total ?? 0)}
            onclick={() => (offset = offset + limit)}
            class="rounded border border-line-strong px-2 py-0.5 text-muted disabled:opacity-40"
          >
            下一页
          </button>
        </div>
      {/if}
    {/if}
  </Card>

  <PlaceDrawer
    id={placeId}
    onClose={() => (placeId = null)}
    onOpenVisit={(_vid, date) => go('/timeline', { date, visit: _vid })}
  />
</div>
