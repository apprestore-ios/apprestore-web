<script setup lang="ts">
import Icon from '../components/Icon.vue'

defineProps<{ target: string }>()

const orbs = [
  ['shieldCheck', 'violet', 'a'], ['key', 'amber', 'b'], ['store', 'pink', 'c'],
  ['share', 'sky', 'd'], ['library', '', 'e'],
]
</script>

<template>
  <main class="home">
    <div class="space" aria-hidden="true">
      <i></i><i></i><i></i>
      <span class="orb core"><Icon name="download" :size="42" /></span>
      <span v-for="[icon, color, place] in orbs" :key="icon" class="orb" :class="[color, place]">
        <Icon :name="icon" :size="24" />
      </span>
    </div>
    <h1>Ваши приложения возвращаются</h1>
    <p>Из Safari, без компьютера и кабеля.</p>
    <RouterLink class="button primary home-btn" :to="{ name: target }">Открыть каталог</RouterLink>
  </main>
</template>

<style>
html:has(.home), body:has(.home) { height: 100%; overflow: hidden; overscroll-behavior: none; }
.app-shell .content:has(.home) { min-height: 0; }
.home { --orbit: min(300px, 80vw, 36dvh); display: grid; gap: var(--s3); width: 100%; max-width: 420px; margin: 0 auto; text-align: center; }
.space { position: relative; width: var(--orbit); height: var(--orbit); margin: 0 auto; }
.space i { position: absolute; inset: 0; border: 1px solid #ffffff1a; border-radius: 50%; }
.space i:nth-child(2) { inset: 14%; border-color: #ffffff2b; }
.space i:nth-child(3) { inset: 27%; border-color: #3dffc066; }
.space .orb { position: absolute; width: 16%; height: 16%; border-radius: 30%; }
.space .orb svg { width: 50%; height: 50%; }
.space .core { top: 35%; left: 35%; width: 30%; height: 30%; }
.space .a { top: 10%; left: 10%; }
.space .b { top: 59%; left: 82%; }
.space .c { top: 8%; left: 73%; }
.space .d { top: 68%; left: 9%; }
.space .e { top: 84%; left: 47%; }
.home h1 { margin: var(--s2) 0 0; font-size: clamp(22px, 6.5vw, 30px); line-height: 1.3; }
.home p { margin: 0; color: var(--muted); }
.home .home-btn { display: grid; place-items: center; min-height: 50px; border-radius: 25px; font-weight: 600; text-decoration: none; }
</style>
