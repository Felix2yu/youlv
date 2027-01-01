<script lang="ts">
  import { api } from '../api';
  import { dur, hhmm, temp } from '../format';
  import type { Activity, VisitDetail } from '../types';
  import Badge from './Badge.svelte';
  import Button from './Button.svelte';
  import Dot from './Dot.svelte';
  import EditVisit from './EditVisit.svelte';
  import ErrorBox from './ErrorBox.svelte';
  import Row from './Row.svelte';

  let {
    d,
    weather,
    activities,
    onSaved,
    onDeleted
  }: {
    d: VisitDetail;
    weather: { temp_c?: number; condition?: string; level?: string } | null;
    activities: Activity[];
    onSaved: () => void;
    onDeleted: () => void;
  } = $props();

  let editing = $state(false);
  let confirmDel = $state(false);
  let busy = $state(false);
  let err = $state<string | null>(null);

  async function remove() {
    busy = true;
    err = null;
    try {
      await api.deleteVisit(d.id);
      onDeleted();
    } catch (e) {
      err = e instanceof Error ? e.message : String(e);
      busy = false;
    }
  }

  // 绑定方式的中文说法。库里存的是英文枚举，界面上不能裸着露出「temporal」。
  const METHOD_CN: Record<string, string> = {
    manual: '手动录入',
    exact: '同名唯一命中',
    nearest: '同名最近匹配',
    temporal: '按同一时刻人在哪匹配',
    created: '新建地点',
    unresolved: '没对上地点',
    empty: '无坐标',
    name: '按名称匹配'
  };

  function methodCN(v?: string | null): string {
    if (!v) return '—';
    return METHOD_CN[v] ?? v;
  }

  // 置信度同理：high/low 直接显示会像是内部字段漏出来了。
  function confidenceCN(v?: string | null): string {
    if (!v) return '—';
    return { high: '高', medium: '中', low: '低', none: '无', exact: '精确' }[v] ?? v;
  }
</script>

{#snippet weatherRow()}
  {#if weather?.temp_c != null}{temp(weather.temp_c)}{/if}
  {#if weather?.condition}
    {weather.condition}{/if}
  {#if weather?.level && weather.level !== 'exact'}
    <span class="ml-1 text-[11px] text-warn">近似</span>
  {/if}
{/snippet}

<div class="flex flex-col gap-3">
  <div class="flex items-start gap-2">
    <div class="min-w-0 flex-1">
      <div class="flex items-center gap-1.5">
        <Dot color={d.color} />
        <span class="text-[15px] font-semibold">{d.display_name || d.place_name}</span>
      </div>
      <div class="mt-0.5 text-[12px] text-muted">
        {[d.city, d.district].filter(Boolean).join(' ') || '未标注城市'}
      </div>
    </div>
    <Button size="sm" variant="ghost" onclick={() => (editing = !editing)}>
      {editing ? '收起' : '编辑'}
    </Button>
  </div>

  {#if editing}
    <EditVisit
      {d}
      {activities}
      onCancel={() => (editing = false)}
      onSaved={() => {
        editing = false;
        onSaved();
      }}
    />
  {/if}

  <div class="flex flex-wrap items-center gap-1.5">
    <Badge tone="accent">{d.activity || '未分类'}</Badge>
    {#if d.coord_frame === 'gcj02_mislabeled'}
      <Badge tone="warn" title="这行到访的原始坐标疑似未做坐标系换算，已自动纠正">坐标已纠正</Badge>
    {/if}
    {#if d.resolve_confidence === 'low'}
      <Badge tone="warn" title="到访坐标距最近同名地点较远，绑定置信度低">绑定不确定</Badge>
    {/if}
    {#each d.tags ?? [] as t (t)}
      <Badge>{t}</Badge>
    {/each}
  </div>

  <div>
    <Row k="抵达" v={`${d.local_date} ${hhmm(d.arrived_at)}`} />
    <Row k="离开" v={d.departed_at ? hhmm(d.departed_at) : '未记录'} />
    <Row k="停留" v={dur(d.duration_s)} />
    <Row k="星期" v={['周日', '周一', '周二', '周三', '周四', '周五', '周六'][d.local_dow]} />
    <!-- 没有温度也没有天气现象时整行不显示：手录的到访本来就没有天气，
         留一行「— 近似」既不准确也占地方。 -->
    {#if weather && (weather.temp_c != null || weather.condition)}
      <Row k="天气" v={weatherRow} />
    {/if}
  </div>

  {#if d.note}
    <div
      class="rounded-md border border-line bg-raised px-2 py-1.5 text-[12px] leading-relaxed text-muted"
    >
      {d.note}
    </div>
  {/if}

  <div>
    <div class="mb-1 text-[11px] text-faint">坐标</div>
    <div class="tnum text-[12px] text-muted">
      {#if d.lat != null}
        WGS-84 {d.lat.toFixed(6)}, {d.lon?.toFixed(6)}
        <br />
        GCJ-02 {d.lat_gcj?.toFixed(6)}, {d.lon_gcj?.toFixed(6)}
      {:else}
        这条到访没有坐标
      {/if}
    </div>
    {#if d.lat_raw != null && d.lat != null && d.lat_raw !== d.lat}
      <div class="tnum mt-1 text-[11px] text-faint">
        原始值 {d.lat_raw.toFixed(6)}, {d.lon_raw?.toFixed(6)}
      </div>
    {/if}
  </div>

  <div>
    <div class="mb-1 text-[11px] text-faint">解析依据</div>
    <Row k="绑定方式" v={methodCN(d.resolve_method)} />
    <Row k="距离" v={d.resolve_dist_m != null ? `${d.resolve_dist_m.toFixed(2)} m` : '—'} />
    <Row k="置信度" v={confidenceCN(d.resolve_confidence)} />
    <Row k="坐标系" v={d.coord_frame || '—'} />
  </div>

  {#if d.import_batch_no}
    <div class="text-[11px] text-faint">
      来自导入批次 <span class="tnum">{d.import_batch_no}</span>
    </div>
  {/if}

  {#if err}<ErrorBox>{err}</ErrorBox>{/if}

  <div class="mt-1 flex items-center gap-2 border-t border-line pt-2">
    {#if confirmDel}
      <span class="text-[12px] text-danger">删掉就找不回来了，确定？</span>
      <Button size="sm" variant="ghost" onclick={() => (confirmDel = false)} disabled={busy}>
        再想想
      </Button>
      <Button size="sm" variant="danger" onclick={remove} disabled={busy}>
        {busy ? '删除中' : '确认删除'}
      </Button>
    {:else}
      <Button size="sm" variant="plain" onclick={() => (confirmDel = true)}>删除这条到访</Button>
    {/if}
  </div>
</div>
