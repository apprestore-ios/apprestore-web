<script setup lang="ts">
import { computed, defineAsyncComponent, onScopeDispose, ref, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { productDisplayName } from '../api/types.ts'
import { useSession } from '../composables/useSession.ts'
import {
  readCatalogSection,
  writeCatalogSection,
  type CatalogSection,
} from '../composables/catalogSectionStorage.ts'
import { language, t } from '../i18n/index.ts'
import ConfirmDialog from '../components/ConfirmDialog.vue'
import Icon from '../components/Icon.vue'
import MessageDialog from '../components/MessageDialog.vue'
import CatalogView from '../views/CatalogView.vue'
import LibraryView from '../views/LibraryView.vue'
import LoginView from '../views/LoginView.vue'
import HomeView from '../views/HomeView.vue'
import { loadSettings, loadDebug, loadProfile, loadStoreAdmin } from '../views/lazy.ts'
import { installAuthNavigation } from './authNavigation.ts'

const year = new Date().getFullYear()
const SettingsView = defineAsyncComponent(loadSettings)
const DebugView = defineAsyncComponent(loadDebug)
const ProfileView = defineAsyncComponent(loadProfile)
const StoreAdminView = defineAsyncComponent(loadStoreAdmin)
const supportUrl = 'https://t.me/dizabled'
const channelUrl = 'https://t.me/apprestore_ios'
const route = useRoute()
const router = useRouter()
const session = useSession()
const systemNotice = computed(() => !!session.error || session.connectionError)
const libraryAvailable = computed(
  () => session.current !== null && (!session.current.mode.public || session.authenticated),
)
const sections = computed(() => {
  const personal = session.authenticated && !session.current?.mode.service
  return [
    { name: 'catalog', icon: 'app', label: t.value.available, shown: libraryAvailable.value },
    { name: 'library', icon: 'download', label: t.value.downloads, shown: libraryAvailable.value },
    {
      name: 'profile',
      icon: 'profile',
      label: t.value.profile,
      shown: personal,
      load: loadProfile,
    },
    {
      name: 'debug',
      icon: 'debug',
      label: t.value.debug,
      shown: session.current?.mode.debug,
      load: loadDebug,
    },
    {
      name: 'settings',
      icon: 'settings',
      label: t.value.settings,
      shown: session.current?.mode.admin,
      load: loadSettings,
    },
    {
      name: 'storeAdmin',
      icon: 'library',
      label: t.value.storeAdmin,
      shown: session.current?.mode.storeAdmin,
      load: loadStoreAdmin,
    },
  ].filter((section) => section.shown)
})
const homeTarget = computed(() =>
  session.authenticated || libraryAvailable.value ? 'catalog' : 'login',
)
const personal = computed(() => session.authenticated && !session.current?.mode.service)
const tabs = computed(() => [
  { name: 'home', icon: 'home', label: 'Главная' },
  { name: 'catalog', icon: 'app', label: 'Каталог' },
  { name: 'library', icon: 'download', label: 'Загрузки' },
  {
    name: personal.value ? 'profile' : 'login',
    icon: 'profile',
    label: 'Аккаунт',
  },
])
const tools = computed(() =>
  sections.value.filter((section) => ['debug', 'settings', 'storeAdmin'].includes(section.name)),
)
const menuOpen = ref(false)
// The interface is Russian only.
watch(
  language,
  (value) => {
    if (value !== 'ru') language.value = 'ru'
  },
  { immediate: true, flush: 'sync' },
)
const canGoBack = ref(false)
watch(
  () => route.fullPath,
  () => {
    menuOpen.value = false
    canGoBack.value =
      Boolean(window.history.state?.back) && route.name !== 'login' && route.name !== 'home'
  },
  { immediate: true },
)
const workspace = computed(() =>
  session.current?.mode.service
    ? route.name === 'catalog'
      ? 'catalog'
      : 'library'
    : route.name === 'library' || route.name === 'profile'
      ? route.name
      : 'catalog',
)
const catalogSection = ref<CatalogSection>(readCatalogSection())
watch(catalogSection, writeCatalogSection)
const librarySection = ref<'downloads' | 'shares'>('downloads')
const downloadsStarted = ref(0)

function showDownloads() {
  librarySection.value = 'downloads'
  downloadsStarted.value++
}

watch(
  () => session.authenticated && session.current?.shareCount,
  (shares) => {
    if (!shares) librarySection.value = 'downloads'
  },
)

const confirmingLogout = ref(false)

function requestLogout() {
  session.actionError = ''
  confirmingLogout.value = !session.busy && session.signedIn
}

async function logout() {
  if (await session.logout()) confirmingLogout.value = false
}

function closeLogout() {
  confirmingLogout.value = false
  session.actionError = ''
}

watch(
  () => session.signedIn,
  (signedIn) => {
    if (!signedIn) confirmingLogout.value = false
  },
)
onScopeDispose(
  installAuthNavigation(
    router,
    () =>
      session.current && {
        signedIn: session.authenticated,
        debug: session.current.mode.debug,
        admin: session.current.mode.admin,
        storeAdmin: session.current.mode.storeAdmin,
        service: session.current.mode.service,
        public: session.current.mode.public,
      },
  ),
)
</script>

<template>
  <div class="shell app-shell" :class="{ 'menu-open': menuOpen }" @keydown.esc="menuOpen = false">
    <header class="topbar">
      <RouterLink class="brand" :to="{ name: 'home' }" :aria-label="productDisplayName">
        <img class="brand-mark" src="/logo.svg" alt="" width="34" height="34" />
        <span>AppRestore <small>Utility</small></span>
      </RouterLink>
      <button
        class="icon-button topbar-menu"
        type="button"
        :aria-label="t.menu"
        :aria-expanded="menuOpen"
        aria-controls="app-menu"
        @click="menuOpen = !menuOpen"
      >
        <Icon :name="menuOpen ? 'close' : 'more'" :size="24" />
      </button>
    </header>
    <div class="scrim" aria-hidden="true" @click="menuOpen = false"></div>
    <nav id="app-menu" class="menu-sheet" :aria-label="t.menu">
      <RouterLink
        v-for="section in tools"
        :key="section.name"
        class="side-link"
        :to="{ name: section.name }"
      >
        <Icon :name="section.icon" :size="24" />
        <span>{{ section.label }}</span>
      </RouterLink>
      <a class="side-link" :href="supportUrl" target="_blank" rel="noopener noreferrer">
        <Icon name="support" :size="24" />
        <span>{{ t.support }}</span>
      </a>
      <a class="side-link" :href="channelUrl" target="_blank" rel="noopener noreferrer">
        <Icon name="telegram" :size="24" />
        <span>{{ t.channel }}</span>
      </a>
      <button
        v-if="session.signedIn"
        class="side-link danger-link"
        type="button"
        :disabled="session.busy"
        @click="requestLogout"
      >
        <Icon name="logout" :size="24" />
        <span>{{ t.logout }}</span>
      </button>
    </nav>
    <nav class="tabbar" :aria-label="t.sections">
      <RouterLink
        v-for="tab in tabs"
        :key="tab.label"
        :class="{ chosen: route.name === tab.name }"
        :to="{ name: tab.name }"
      >
        <Icon :name="tab.icon" :size="26" />
        <span>{{ tab.label }}</span>
      </RouterLink>
    </nav>
    <div class="content">
      <button v-if="canGoBack" class="back-link" type="button" @click="router.back()">
        <Icon name="back" :size="20" />
        {{ t.back }}
      </button>
      <div v-if="systemNotice" class="notice" role="alert">
        {{
          session.connectionError
            ? session.current?.mode.ish
              ? t.ishConnectionLost
              : t.connectionLost
            : session.error
        }}
      </div>
      <HomeView v-if="route.name === 'home'" :target="homeTarget" />
      <div v-else-if="!session.current && !systemNotice" class="welcome">
        <div class="skeleton hero-skeleton"></div>
        <div class="panel skeleton form-skeleton"></div>
      </div>
      <Suspense v-else-if="session.current">
        <SettingsView
          v-if="session.current.mode.admin && route.name === 'settings'"
          :state="{
            ...session.current,
            auth: {
              ...session.current.auth,
              busy:
                session.current.auth.busy ||
                session.busy ||
                (session.twoFactor && Boolean(session.current.account)),
            },
          }"
          @changed="session.deviceChanged"
        />
        <DebugView
          v-else-if="session.current.mode.debug && route.name === 'debug'"
          :state="session.current"
          :system-notice="systemNotice"
        />
        <StoreAdminView v-else-if="session.current.mode.storeAdmin && route.name === 'storeAdmin'" />
        <LoginView
          v-else-if="
            !session.authenticated &&
            !(libraryAvailable && (route.name === 'library' || route.name === 'catalog'))
          "
          :session="session"
        />
        <!-- Lists keep their search, page and transfers while another tab is open. -->
        <KeepAlive
          v-else-if="route.name !== 'login' && route.name !== 'debug'"
          :key="session.current.account?.id ?? (session.current.mode.service ? 'service' : 'local')"
          exclude="ProfileView"
        >
          <ProfileView
            v-if="workspace === 'profile'"
            :state="session.current"
            :logging-out="session.busy"
            @logout="requestLogout"
          />
          <LibraryView
            v-else-if="workspace === 'library'"
            v-model:section="librarySection"
            :state="session.current"
            :system-notice="systemNotice"
            :downloads-started="downloadsStarted"
            @expired="session.refresh"
            @state="session.acceptState"
          />
          <CatalogView
            v-else
            v-model:section="catalogSection"
            :state="session.current"
            :system-notice="systemNotice"
            @expired="session.refresh"
            @state="session.acceptState"
            @downloads="showDownloads"
          />
        </KeepAlive>
        <template #fallback>
          <main class="workspace" aria-busy="true">
            <div class="panel skeleton form-skeleton"></div>
          </main>
        </template>
      </Suspense>
      <footer class="app-footer">© {{ year }} AppRestore Utility</footer>
    </div>
    <MessageDialog
      v-if="session.actionError && !confirmingLogout"
      :code="session.actionError"
      @close="session.actionError = ''"
    />
    <ConfirmDialog
      v-if="confirmingLogout"
      :title="t.confirmLogout"
      :action="t.logout"
      :busy="session.busy"
      :error="session.actionError"
      @close="closeLogout"
      @confirm="logout"
    >
      <p>{{ t.logoutText }}</p>
    </ConfirmDialog>
  </div>
</template>
