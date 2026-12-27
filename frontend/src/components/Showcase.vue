<script setup lang="ts">
import { t } from '../i18n/index.ts'
import AppArtwork from './AppArtwork.vue'

defineProps<{
  rows: readonly { id: string | number; name: string; icon?: string }[]
  busy: boolean
}>()
const emit = defineEmits<{ get: [index: number] }>()
</script>

<template>
  <div class="showcase">
    <article v-for="(row, index) in rows.slice(0, 6)" :key="row.id" class="poster">
      <AppArtwork :src="row.icon" />
      <strong>{{ row.name }}</strong>
      <button type="button" :disabled="busy" @click="emit('get', index)">{{ t.download }}</button>
    </article>
  </div>
</template>

<style>
.showcase { display: flex; flex-shrink: 0; gap: 12px; margin-bottom: var(--s3); overflow-x: auto; scroll-snap-type: x mandatory; scrollbar-width: none; }
.poster { display: grid; grid-template-columns: auto 1fr; gap: 12px; flex: 0 0 250px; align-content: space-between; align-items: center; min-height: 150px; padding: 18px; border-radius: 28px; background: linear-gradient(135deg, #c7a6ff, #7a4dff); color: #0b1020; scroll-snap-align: start; }
.poster:nth-child(3n + 2) { background: linear-gradient(135deg, #ffd36b, #ff7a45); }
.poster:nth-child(3n) { background: linear-gradient(135deg, #3dffc0, #00b8c4); }
.poster strong { display: -webkit-box; overflow: hidden; font-size: 17px; -webkit-box-orient: vertical; -webkit-line-clamp: 2; }
.poster button { grid-column: 1 / -1; min-height: 44px; border: 0; border-radius: 22px; background: #0b1020; color: #fff; font-weight: 700; }
</style>
