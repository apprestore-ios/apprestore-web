<script setup lang="ts">
import { ref } from 'vue'
import Icon from '../components/Icon.vue'

defineProps<{ target: string }>()

const tiles = ['app', 'download', 'store', 'library', 'shieldCheck', 'key', 'refresh', 'share']
const features = [
  { icon: 'refresh', title: 'Удалённые приложения', text: 'Установите то, что пропало из App Store.' },
  { icon: 'library', title: 'Любая версия', text: 'Выберите нужную версию, даже самую старую.' },
  { icon: 'download', title: 'Без кабеля', text: 'Установка по воздуху прямо из Safari.' },
  { icon: 'lock', title: 'Ваш Apple ID', text: 'Приложения загружаются под вашей учётной записью.' },
  {
    icon: 'plus',
    title: 'Даже то, чего у вас не было',
    text: 'Скачайте под свой Apple ID приложения, которые вы никогда не покупали и не загружали.',
    wide: true,
  },
]
const steps = [
  { title: 'Войдите с Apple ID', text: 'Данные остаются только на вашем устройстве.' },
  { title: 'Выберите приложение', text: 'Найдите его в каталоге и отметьте версию.' },
  { title: 'Нажмите «Установить»', text: 'Иконка появится на экране «Домой».' },
]

const about = ref(false)
</script>

<template>
  <main class="home">
    <section class="home-hero">
      <span class="ny-hat" aria-hidden="true"></span>
      <p class="home-eyebrow">AppRestore Collection</p>
      <h1>Ваши приложения. <span>В&nbsp;одном каталоге.</span></h1>
      <p class="home-lead">
        AppRestore IOS — каталог приложений для iPhone и iPad. Выберите нужное и установите прямо из
        Safari. Быстро, понятно и без кабеля.
      </p>
      <RouterLink class="home-btn main" :to="{ name: target }">Открыть каталог →</RouterLink>
      <a class="home-btn" href="https://t.me/apprestore_ios" target="_blank" rel="noopener noreferrer">
        <Icon name="telegram" :size="22" /> Мы в Telegram
      </a>
    </section>

    <div v-for="row in 2" :key="row" class="home-marquee" :class="{ back: row === 2 }" aria-hidden="true">
      <div class="home-track">
        <span v-for="(tile, index) in [...tiles, ...tiles]" :key="index" class="home-tile">
          <Icon :name="tile" :size="26" />
        </span>
      </div>
    </div>

    <button class="home-btn about" type="button" :aria-expanded="about" @click="about = !about">
      Что такое AppRestore IOS? {{ about ? '▴' : '▾' }}
    </button>

    <template v-if="about">
    <section id="home-features" class="home-section">
      <h2>Что умеет утилита?</h2>
      <div class="home-grid">
        <article
          v-for="item in features"
          :key="item.title"
          class="home-card"
          :class="{ wide: item.wide }"
        >
          <span class="home-card-icon"><Icon :name="item.icon" :size="22" /></span>
          <h3>{{ item.title }}</h3>
          <p>{{ item.text }}</p>
        </article>
      </div>
    </section>

    <section class="home-section">
      <h2>Всего три шага!</h2>
      <ol class="home-steps">
        <li v-for="(step, index) in steps" :key="step.title">
          <span class="home-step-number">{{ index + 1 }}</span>
          <span>
            <strong>{{ step.title }}</strong>
            <small>{{ step.text }}</small>
          </span>
        </li>
      </ol>
    </section>

    </template>
  </main>
</template>

<style>
.home { display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--s4); width: 100%; max-width: 640px; margin: 0 auto; }
.home-hero { position: relative; display: grid; gap: var(--s3); padding: 40px 18px 24px; border: 1px solid #ffffff1f; border-radius: 34px; background: radial-gradient(circle at 90% 0, #31466b, transparent 55%), #151b29; }
.home-eyebrow { margin: 0; text-align: center; color: var(--muted); font-size: 12px; font-weight: 700; letter-spacing: 0.3em; text-transform: uppercase; }
.home-eyebrow::before { content: ''; display: inline-block; width: 9px; height: 9px; margin-right: 12px; border-radius: 50%; background: #9cc0ff; box-shadow: 0 0 12px #9cc0ff; }
.home-hero h1 { margin: var(--s4) 0 0; font-size: clamp(32px, 9vw, 48px); line-height: 1.08; letter-spacing: -0.04em; }
.home-hero h1 span { display: block; background: linear-gradient(90deg, #8ab4f8, #4f7df0, #7b64ee); background-clip: text; color: transparent; }
.home-lead { margin: 0 0 var(--s2); color: var(--muted); font-size: 16px; line-height: 1.5; }
.home .home-btn { display: flex; align-items: center; justify-content: center; gap: 10px; min-height: 56px; border: 1px solid #ffffff22; border-radius: 24px; background: #ffffff0d; color: #fff; font: 700 17px/1.2 inherit; font-family: inherit; text-decoration: none; }
.home .home-btn.main { border-color: #5b80ee; background: linear-gradient(135deg, #3862e3, #2a4fd0); box-shadow: 0 12px 34px -10px #3862e3; }
.home .home-btn.about { border-color: #3d5a8f; background: #17213a; }
.home-marquee { overflow: hidden; mask-image: linear-gradient(90deg, transparent, #000 12%, #000 88%, transparent); }
.home-track { display: flex; gap: var(--s3); width: max-content; animation: home-run 28s linear infinite; }
.back .home-track { animation-direction: reverse; }
.home-tile { display: grid; place-items: center; width: 60px; height: 60px; border: 1px solid #ffffff1c; border-radius: 16px; background: #1a2030; }
@keyframes home-run { to { transform: translateX(calc(-50% - var(--s3) / 2)); } }
.home-section h2 { margin: 0 0 var(--s3); font-size: 24px; }
.home-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--s3); }
.home-card, .home-steps li { border: 1px solid #ffffff1c; border-radius: 22px; background: #1a2030; }
.home-card { padding: var(--s4); }
.home-card.wide { grid-column: 1 / -1; }
.home-card-icon, .home-step-number { flex-shrink: 0; display: grid; place-items: center; width: 40px; height: 40px; border-radius: 12px; background: #243252; }
.home-card h3 { margin: var(--s3) 0 var(--s1); font-size: 16px; }
.home-card p, .home-steps small { display: block; margin: 0; color: var(--muted); font-size: 14px; line-height: 1.35; }
.home-steps { display: grid; gap: var(--s2); margin: 0; padding: 0; list-style: none; }
.home-steps li { display: flex; align-items: center; gap: var(--s3); padding: var(--s3) var(--s4); }
.home-steps strong { display: block; font-size: 16px; }
@media (prefers-reduced-motion: reduce) { .home-track { animation: none; } }
</style>
