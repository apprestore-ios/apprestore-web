<script setup lang="ts">
defineProps<{ target: string }>()

const tiles = ['#2f2be8', '#111318', '#fff', '#ff6b45', '#fff', '#c8f23a', '', '#2f2be8', '#111318', '#ff6b45', '#fff', '#9bb0ff']
</script>

<template>
  <main class="home">
    <div class="home-grid" aria-hidden="true">
      <span v-for="(color, index) in tiles" :key="index" :class="{ slot: !color }" :style="{ backgroundColor: color || '#fff' }"></span>
    </div>
    <h1>Верните приложение на место</h1>
    <p>Приложения, которых нет в App Store, устанавливаются на iPhone прямо из Safari.</p>
    <RouterLink class="home-btn main" :to="{ name: target }">Открыть каталог</RouterLink>
    <a class="home-btn" href="https://t.me/apprestore_ios" target="_blank" rel="noopener noreferrer">Канал в Telegram</a>
  </main>
</template>

<style>
.home { display: grid; gap: var(--s4); width: 100%; max-width: 440px; margin: 0 auto; }
.home-grid { display: grid; grid-template-columns: repeat(4, 1fr); gap: var(--s3); }
.home-grid span { aspect-ratio: 1; border-radius: 18px; }
.home-grid .slot { border: 2px dashed #2f2be8; animation: home-fill 3s ease-in-out infinite alternate; }
@keyframes home-fill { to { box-shadow: inset 0 0 0 40px #c8f23a; } }
.home h1 { margin: var(--s2) 0 0; font-size: clamp(28px, 8vw, 38px); line-height: 1.12; }
.home p { margin: 0; color: var(--muted); }
.home .home-btn { display: grid; place-items: center; min-height: 52px; border-radius: 14px; background: #fff; color: #111318; font-weight: 600; text-decoration: none; }
.home .home-btn.main { background: #2f2be8; color: #fff; }
@media (prefers-reduced-motion: reduce) { .home-grid .slot { animation: none; } }
</style>
