<script lang="ts">
  import { dur, hhmm } from '../format';
  import { MODE_CN, type Trip } from '../types';

  /** 一段路程。刻意做得比到访行浅一档：它是背景信息，不是主体。 */
  let { t }: { t: Trip } = $props();

  const mode = $derived(MODE_CN[t.mode] || t.mode_raw || '出行');
</script>

<li class="border-b border-line bg-raised/40 last:border-0">
  <div class="flex gap-3 px-3 py-1.5">
    <div class="w-10 shrink-0 text-right">
      <div class="tnum text-[11px] text-faint">{hhmm(t.from_at)}</div>
      <div class="tnum text-[11px] text-faint">{hhmm(t.to_at)}</div>
    </div>
    <div class="flex min-w-0 flex-1 items-center gap-1.5 text-[12px] text-muted">
      <span class="shrink-0 text-faint" aria-hidden="true">↓</span>
      <span class="shrink-0">{mode}</span>
      <span class="truncate">{t.from_place || '未知地点'} → {t.to_place || '未知地点'}</span>
      <span class="tnum ml-auto shrink-0 text-[11px] text-faint">{dur(t.duration_s)}</span>
    </div>
  </div>
</li>
