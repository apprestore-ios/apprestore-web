<script setup lang="ts">
import { ref, watch } from 'vue'
import type { Session } from '../composables/useSession.ts'
import { t } from '../i18n/index.ts'
import Icon from '../components/Icon.vue'
import Modal from '../components/Modal.vue'

const props = defineProps<{ session: Session }>()
const passwordVisible = ref(false)
const showingCodeHelp = ref(false)

function login() {
  if (props.session.canSubmit) passwordVisible.value = false
  return props.session.login()
}

function enter(event: KeyboardEvent) {
  if (
    event.isComposing ||
    !(event.target instanceof HTMLInputElement) ||
    event.target.type === 'checkbox'
  )
    return
  event.preventDefault()
  if (matchMedia('(hover: hover) and (pointer: fine)').matches) void login()
}

watch(
  () => props.session.signedIn,
  (signedIn) => {
    if (!signedIn) showingCodeHelp.value = false
  },
)
</script>

<template>
  <main class="welcome signin">
    <section class="panel login-panel">
      <button
        v-if="session.twoFactor"
        class="back-link login-back"
        type="button"
        @click="session.restartLogin"
      >
        <Icon name="back" :size="20" />
        {{ t.back }}
      </button>
      <img class="login-logo" src="/logo.svg" alt="" width="64" height="64" />
      <h1 class="login-title">{{ t.signInTitle }}</h1>
      <p class="login-text">{{ t.signInText }}</p>
      <div v-if="session.busy" class="login-progress" role="status" aria-live="polite">
        <span class="spinner"></span>
        <span>{{ t.signingIn }}</span>
      </div>
      <form v-else @submit.prevent="" @keydown.enter="enter">
        <div v-if="!session.savedVerification" class="field-group">
          <input
            v-model="session.form.email"
            type="text"
            :aria-label="t.loginIdentifier"
            :placeholder="t.loginIdentifier"
            autocomplete="username"
            autocapitalize="none"
            spellcheck="false"
            maxlength="320"
          />
          <span class="password-field">
            <input
              id="login-password"
              v-model="session.form.password"
              :type="passwordVisible ? 'text' : 'password'"
              :aria-label="t.password"
              :placeholder="t.password"
              autocomplete="current-password"
              autocapitalize="none"
              spellcheck="false"
              maxlength="1024"
            />
            <button
              class="icon-button text-button password-toggle"
              type="button"
              :aria-label="passwordVisible ? t.hidePassword : t.showPassword"
              :title="passwordVisible ? t.hidePassword : t.showPassword"
              :aria-pressed="passwordVisible"
              aria-controls="login-password"
              @keydown.enter.stop
              @mousedown.prevent
              @click="passwordVisible = !passwordVisible"
            >
              <Icon :name="passwordVisible ? 'eyeOff' : 'eye'" />
            </button>
          </span>
        </div>
        <label v-if="session.twoFactor" class="code-field">
          <span class="code-label">{{ t.twoFactor }}</span>
          <input
            v-model="session.form.code"
            class="code-input"
            inputmode="numeric"
            autocomplete="one-time-code"
            maxlength="6"
            :aria-label="t.code"
            placeholder="••••••"
            @input="session.form.code = session.form.code.replace(/\D/g, '')"
          />
        </label>
        <label v-if="!session.savedVerification" class="remember-me">
          <input v-model="session.form.remember" type="checkbox" />
          {{ t.rememberMe }}
        </label>
        <button class="primary wide" type="button" :disabled="!session.canSubmit" @click="login">
          {{ t.signIn }}
        </button>
        <div v-if="session.twoFactor" class="login-actions">
          <button class="text-button" type="button" @click="showingCodeHelp = true">
            {{ t.codeHelp }}
          </button>
        </div>
      </form>
    </section>
  </main>
  <Modal v-if="showingCodeHelp" :title="t.codeHelp" @close="showingCodeHelp = false">
    <div class="code-help">
      <section>
        <h3>{{ t.codeHelpCredentialsTitle }}</h3>
        <p>{{ t.codeHelpCredentials }}</p>
      </section>
      <section>
        <h3>{{ t.codeHelpOfflineTitle }}</h3>
        <p>{{ t.codeHelpOfflineDevice }}</p>
        <ol>
          <li>{{ t.codeHelpOfflineDisconnect }}</li>
          <li>{{ t.codeHelpOfflineSettings }}</li>
          <li>{{ t.codeHelpOfflineGenerate }}</li>
          <li>{{ t.codeHelpOfflineReturn }}</li>
        </ol>
      </section>
    </div>
  </Modal>
</template>

<style>
.content > .signin {
  width: 100%;
  max-width: 400px;
  margin: clamp(var(--s4), 8vh, 72px) auto var(--s4);
}
.signin .login-panel {
  position: relative;
  padding: var(--s6) var(--s5) var(--s5);
  border-radius: 28px;
  text-align: center;
}
.login-back {
  position: absolute;
  top: var(--s3);
  left: var(--s3);
}
.login-logo {
  display: block;
  width: 64px;
  height: 64px;
  margin: 0 auto var(--s4);
  border-radius: 50%;
  box-shadow: 0 12px 28px -14px #000c;
}
.login-title {
  margin: 0;
  font-size: 22px;
  font-weight: 650;
  letter-spacing: -0.02em;
}
.login-text {
  margin: var(--s2) auto 0;
  max-width: 300px;
  color: var(--muted);
  font-size: 14px;
  line-height: 1.4;
}
.signin form {
  margin-top: var(--s5);
  text-align: left;
}
.field-group {
  border: 1px solid color-mix(in srgb, var(--line) 34%, transparent);
  border-radius: 14px;
  overflow: hidden;
  background: color-mix(in srgb, var(--surface) 55%, transparent);
}
.signin .field-group input {
  display: block;
  width: 100%;
  margin: 0;
  min-height: 50px;
  border: 0;
  border-radius: 0;
  background: transparent;
  box-shadow: none;
  font-size: 16px;
  padding: 0 var(--s4);
}
.signin .field-group input:focus-visible {
  box-shadow: none;
  background: color-mix(in srgb, var(--surface) 40%, transparent);
}
.field-group > input {
  border-bottom: 1px solid color-mix(in srgb, var(--line) 26%, transparent) !important;
}
.password-field {
  position: relative;
  display: block;
}
.signin .password-field input {
  padding-right: calc(var(--control) + var(--s2));
}
.password-toggle {
  position: absolute;
  right: var(--s1);
  top: 50%;
  transform: translateY(-50%);
  color: var(--muted);
}
.code-field {
  display: block;
  margin-top: var(--s3);
  text-align: center;
}
.code-label {
  display: block;
  color: var(--muted);
  font-size: 13px;
  margin-bottom: var(--s2);
}
.signin .code-input {
  text-align: center;
  font-size: 24px;
  letter-spacing: 0.4em;
  min-height: 54px;
  border-radius: 14px;
}
.signin form .remember-me {
  min-height: 44px;
  display: flex;
  align-items: center;
  gap: var(--s2);
  margin: var(--s2) 0 var(--s3);
  font-size: 14px;
  color: var(--muted);
}
.remember-me input {
  width: 18px;
  height: 18px;
  min-height: 18px;
  margin: 0;
  padding: 0;
  accent-color: var(--primary);
}
.signin .primary.wide {
  min-height: 50px;
  border-radius: 14px;
  font-size: 16px;
  font-weight: 600;
}
.login-actions {
  display: flex;
  justify-content: center;
  margin-top: var(--s2);
}
.code-help {
  display: grid;
  gap: var(--s5);
}
.code-help h3 {
  margin: 0 0 var(--s2);
  font-size: var(--md);
}
.code-help p {
  margin-bottom: var(--s3);
}
.code-help ol {
  margin: 0;
  padding-left: var(--s5);
  font-size: var(--sm);
}
.code-help li + li {
  margin-top: var(--s2);
}
.login-progress {
  min-height: 160px;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: var(--s3);
  color: var(--muted);
  font-size: var(--sm);
}
</style>
