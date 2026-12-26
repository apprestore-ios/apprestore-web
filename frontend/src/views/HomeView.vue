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
    <a class="home-btn" href="https://t.me/apprestore_ios" target="_blank" rel="noopener noreferrer">Канал в Telegram</a>
  </main>
</template>

<style>
.home { display: grid; gap: var(--s3); width: 100%; max-width: 420px; margin: 0 auto; text-align: center; }
.space { position: relative; width: 300px; height: 300px; margin: 0 auto; }
.space i { position: absolute; inset: 0; border: 1px solid #ffffff1a; border-radius: 50%; }
.space i:nth-child(2) { inset: 42px; border-color: #ffffff2b; }
.space i:nth-child(3) { inset: 82px; border-color: #3dffc066; }
.space .orb { position: absolute; }
.space .core { top: 105px; left: 105px; width: 90px; height: 90px; border-radius: 30px; }
.space .a { top: 30px; left: 30px; }
.space .b { top: 176px; left: 248px; }
.space .c { top: 24px; left: 218px; }
.space .d { top: 204px; left: 26px; }
.space .e { top: 256px; left: 142px; }
.home h1 { margin: var(--s2) 0 0; font-size: clamp(24px, 7vw, 30px); line-height: 1.3; }
.home p { margin: 0 0 var(--s2); color: var(--muted); }
.home .home-btn { display: grid; place-items: center; min-height: 50px; border-radius: 25px; font-weight: 600; text-decoration: none; }
.home a.home-btn:not(.primary) { border: 1px solid #ffffff24; background: #ffffff0f; color: var(--text); }
</style>
