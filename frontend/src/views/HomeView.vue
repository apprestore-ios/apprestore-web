<script setup lang="ts">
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

function scrollDown() {
  document.getElementById('home-features')?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}
</script>

<template>
  <main class="home">
    <section class="home-hero">
      <img class="home-logo" src="/logo.svg" alt="" width="84" height="84" />
      <p class="home-eyebrow">AppRestore Utility</p>
      <h1>Ваши приложения снова на&nbsp;iPhone</h1>
      <p class="home-lead">
        Старые версии, приложения, которых больше нет в App Store, и даже те, что вы никогда не
        скачивали. Под вашим Apple ID, без компьютера и кабеля.
      </p>
      <div class="home-actions">
        <RouterLink class="button primary home-cta" :to="{ name: target }">
          Перейти
          <Icon name="next" :size="20" />
        </RouterLink>
        <button class="home-scroll" type="button" @click="scrollDown">Листайте вниз</button>
      </div>
    </section>

    <div class="home-marquee" aria-hidden="true">
      <div class="home-track">
        <span v-for="(tile, index) in [...tiles, ...tiles]" :key="index" class="home-tile">
          <Icon :name="tile" :size="26" />
        </span>
      </div>
    </div>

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

    <section class="home-final">
      <h2>Готовы начать?</h2>
      <p>Откройте каталог и верните любимые приложения.</p>
      <RouterLink class="button primary home-cta" :to="{ name: target }">
        Перейти
        <Icon name="next" :size="20" />
      </RouterLink>
    </section>
  </main>
</template>

<style>
.home {
  display: grid;
  gap: var(--s6);
  width: 100%;
  max-width: 640px;
  margin: 0 auto;
}
.home-hero {
  text-align: center;
  padding-top: var(--s4);
}
.home-logo {
  display: block;
  margin: 0 auto var(--s4);
  border-radius: 50%;
  box-shadow: 0 18px 40px -18px #000;
}
.home-eyebrow {
  margin: 0;
  color: var(--muted);
  font-size: 13px;
  font-weight: 650;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}
.home-hero h1 {
  margin: var(--s2) 0 0;
  font-size: clamp(30px, 8vw, 44px);
  line-height: 1.08;
  letter-spacing: -0.035em;
}
.home-lead {
  margin: var(--s3) auto 0;
  max-width: 460px;
  color: var(--muted);
  font-size: 16px;
  line-height: 1.45;
}
.home-actions {
  display: grid;
  justify-items: center;
  gap: var(--s2);
  margin-top: var(--s5);
}
.home-cta {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  min-width: 220px;
  min-height: 52px;
  border-radius: 999px;
  font-size: 17px;
  font-weight: 650;
  text-decoration: none;
  border: 0;
  background: linear-gradient(180deg, color-mix(in srgb, var(--primary) 82%, #fff), var(--primary));
  color: var(--on-primary);
  box-shadow: 0 14px 30px -14px var(--primary);
}
.home-scroll {
  min-height: 40px;
  border: 0;
  background: transparent;
  box-shadow: none;
  color: var(--muted);
  font-size: 14px;
}
.home-marquee {
  overflow: hidden;
  mask-image: linear-gradient(90deg, transparent, #000 12%, #000 88%, transparent);
}
.home-track {
  display: flex;
  gap: var(--s3);
  width: max-content;
  animation: home-run 28s linear infinite;
}
.home-tile {
  display: grid;
  place-items: center;
  width: 60px;
  height: 60px;
  border-radius: 16px;
  border: 1px solid #ffffff12;
  background: linear-gradient(180deg, #2c2c2e, #1c1c1e);
  color: #f5f5f7;
}
@keyframes home-run {
  to {
    transform: translateX(calc(-50% - var(--s3) / 2));
  }
}
@media (prefers-reduced-motion: reduce) {
  .home-track {
    animation: none;
  }
}
.home-section h2,
.home-final h2 {
  margin: 0 0 var(--s3);
  font-size: 24px;
  letter-spacing: -0.025em;
}
.home-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: var(--s3);
}
.home-card,
.home-steps li,
.home-final {
  border: 1px solid #ffffff10;
  border-radius: 22px;
  background: #1c1c1e;
}
.home-card {
  padding: var(--s4);
}
.home-card-icon {
  display: grid;
  place-items: center;
  width: 40px;
  height: 40px;
  border-radius: 12px;
  background: #2c2c2e;
  color: #f5f5f7;
}
.home-card h3 {
  margin: var(--s3) 0 var(--s1);
  font-size: 16px;
  letter-spacing: -0.01em;
}
.home-card p {
  margin: 0;
  color: var(--muted);
  font-size: 14px;
  line-height: 1.35;
}
.home-steps {
  display: grid;
  gap: var(--s2);
  margin: 0;
  padding: 0;
  list-style: none;
}
.home-steps li {
  display: flex;
  align-items: center;
  gap: var(--s3);
  padding: var(--s3) var(--s4);
}
.home-steps strong {
  display: block;
  font-size: 16px;
}
.home-steps small {
  display: block;
  margin-top: 2px;
  color: var(--muted);
  font-size: 14px;
}
.home-step-number {
  flex-shrink: 0;
  display: grid;
  place-items: center;
  width: 34px;
  height: 34px;
  border-radius: 50%;
  background: #f5f5f7;
  color: #000;
  font-weight: 700;
}
.home-final {
  padding: var(--s6) var(--s4);
  text-align: center;
}
.home-final p {
  margin: 0 0 var(--s4);
  color: var(--muted);
}
.home a.home-cta {
  background: #f5f5f7 !important;
  border-color: transparent !important;
  color: #000 !important;
  box-shadow: 0 10px 30px -12px #ffffff40;
}
.home-card.wide {
  grid-column: 1 / -1;
}
.home-logo {
  box-shadow:
    0 0 0 1px #ffffff14,
    0 24px 60px -20px #ffffff26;
}
</style>
