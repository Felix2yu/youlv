<script lang="ts">
  import { dur, hhmm } from '../format';
  import type { Visit } from '../types';
  import Badge from './Badge.svelte';
  import Dot from './Dot.svelte';

  /** 到访行。整行可点开详情。 */
  let {
    v,
    onOpen,
    showDate = false
  }: { v: Visit; onOpen: (id: number) => void; showDate?: boolean } = $props();
</script>

<li class="border-b border-line last:border-0">
  <button
    onclick={() => onOpen(v.id)}
    class="flex w-full gap-3 px-3 py-2 text-left transition-colors hover:bg-raised"
  >
    <div class="w-10 shrink-0 pt-0.5 text-right">
      <div class="tnum text-[13px] font-medium">{hhmm(v.arrived_at)}</div>
      <div class="tnum text-[11px] text-faint">
        {v.departed_at ? hhmm(v.departed_at) : '—'}
      </div>
    </div>
    <div class="flex min-w-0 flex-1 flex-col gap-1">
      <div class="flex min-w-0 items-center gap-1.5">
        <Dot color={v.color} />
        <span class="truncate text-[13px] font-medium">{v.place_name}</span>
        {#if showDate}
          <span class="tnum shrink-0 text-[11px] text-faint">{v.local_date}</span>
        {/if}
        {#if v.city}<span class="text-[11px] text-faint">{v.city}</span>{/if}
        {#if v.weather_level && v.weather_level !== 'exact'}
          <Badge tone="warn" title="这一刻没有精确天气，用了附近时间或地点的近似值">天气近似</Badge>
        {/if}
      </div>
      <div class="flex flex-wrap items-center gap-x-2 gap-y-0.5 text-[11px] text-muted">
        <span>{v.activity || '未分类'}</span>
        <span class="tnum">{dur(v.duration_s)}</span>
        {#if v.temp_c != null}<span class="tnum">{Math.round(v.temp_c)}°</span>{/if}
        {#if v.condition}<span>{v.condition}</span>{/if}
        {#each v.tags ?? [] as t (t)}
          <Badge>{t}</Badge>
        {/each}
      </div>
      {#if v.note}
        <div class="text-[12px] leading-relaxed text-muted">{v.note}</div>
      {/if}
    </div>
  </button>
</li>
