<script setup lang="ts">
import { computed } from 'vue'
import type { LibraryItem } from '../api/types.ts'
import { bytes, bitrate } from '../i18n/format.ts'
import Icon from './Icon.vue'

const props = defineProps<{ rows: readonly LibraryItem[] }>()
const active = computed(
  () =>
    props.rows.find((row) => row.status === 'downloading') ??
    props.rows.find((row) => row.status === 'preparing' || row.status === 'queued'),
)
const ready = computed(() => props.rows.filter((row) => row.status === 'done').length)
const percent = computed(() => {
  const row = active.value
  return row && row.total > 0 ? Math.min(100, Math.round((row.received / row.total) * 100)) : 0
})
// Длина окружности радиусом 52
const length = 2 * Math.PI * 52
</script>

<template>
  <section class="hero-load" :class="{ idle: !active }">
    <div class="hero-ring">
      <svg viewBox="0 0 120 120" aria-hidden="true">
        <circle cx="60" cy="60" r="52" class="track" />
        <circle
          cx="60"
          cy="60"
          r="52"
          class="value"
          :stroke-dasharray="length"
          :stroke-dashoffset="active ? length * (1 - percent / 100) : 0"
        />
      </svg>
      <strong v-if="active">{{ percent }}%</strong>
      <Icon v-else name="download" :size="38" />
    </div>
    <div class="hero-copy">
      <template v-if="active">
        <h2>{{ active.name }}</h2>
        <p v-if="active.total > 0">{{ bytes(active.received) }} / {{ bytes(active.total) }}</p>
        <p v-if="active.status === 'downloading' && active.speed > 0">{{ bitrate(active.speed) }}</p>
      </template>
      <template v-else>
        <h2>Всё спокойно</h2>
        <p>Готово к установке: {{ ready }}</p>
      </template>
    </div>
  </section>
</template>

<style>
.hero-load { display: flex; flex-shrink: 0; align-items: center; gap: 18px; margin-bottom: var(--s3); padding: 18px; border: 1px solid #ffffff1f; border-radius: 30px; background: linear-gradient(135deg, #0f7a66, #4a2aa8); color: #fff; }
.hero-ring { position: relative; display: grid; flex-shrink: 0; place-items: center; width: 112px; height: 112px; }
.hero-ring svg { position: absolute; inset: 0; width: 100%; height: 100%; transform: rotate(-90deg); }
.hero-ring circle { fill: none; stroke-width: 9; stroke-linecap: round; }
.hero-ring .track { stroke: #ffffff26; }
.hero-ring .value { stroke: #3dffc0; transition: stroke-dashoffset 0.4s linear; }
.hero-load.idle .value { stroke: #ffffff4d; }
.hero-ring strong { font-size: 24px; font-variant-numeric: tabular-nums; }
.hero-copy { min-width: 0; }
.hero-copy h2 { margin: 0 0 4px; overflow: hidden; font-size: 18px; text-overflow: ellipsis; white-space: nowrap; }
.hero-copy p { margin: 0; color: #e4fff6; font-size: 13px; }
@media (prefers-reduced-motion: reduce) { .hero-ring .value { transition: none; } }
</style>
