<script setup lang="ts">
import { computed, defineAsyncComponent, onScopeDispose, ref, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { productDisplayName, productVersion, repositoryUrl } from '../api/types.ts'
import { useSession } from '../composables/useSession.ts'
import {
  readCatalogSection,
  writeCatalogSection,
  type CatalogSection,
} from '../composables/catalogSectionStorage.ts'
import { theme } from '../composables/usePreferences.ts'
import { language, languages, nextLanguage, t } from '../i18n/index.ts'
import ConfirmDialog from '../components/ConfirmDialog.vue'
import Icon from '../components/Icon.vue'
import MessageDialog from '../components/MessageDialog.vue'
import CatalogView from '../views/CatalogView.vue'
import LibraryView from '../views/LibraryView.vue'
import LoginView from '../views/LoginView.vue'
import { loadSettings, loadDebug, loadProfile, loadStoreAdmin, warm } from '../views/lazy.ts'
import { installAuthNavigation } from './authNavigation.ts'

const version = import.meta.env.VITE_APP_VERSION || productVersion
// The release build bakes in its commit; "-x" marks uncommitted changes.
const commit: string = import.meta.env.VITE_APP_COMMIT || ''
const commitUrl = `${repositoryUrl}/commit/${commit.replace(/-x$/, '')}`
const SettingsView = defineAsyncComponent(loadSettings)
const DebugView = defineAsyncComponent(loadDebug)
const ProfileView = defineAsyncComponent(loadProfile)
const StoreAdminView = defineAsyncComponent(loadStoreAdmin)
const route = useRoute()
const router = useRouter()
const session = useSession()
const systemNotice = computed(() => !!session.error || session.connectionError)
const libraryAvailable = computed(
  () => session.current !== null && (!session.current.mode.public || session.authenticated),
)
const hasSections = computed(
  () =>
    libraryAvailable.value ||
    session.current?.mode.debug ||
    session.current?.mode.admin ||
    session.current?.mode.storeAdmin,
)
const sections = computed(() => {
  const personal = session.authenticated && !session.current?.mode.service
  return [
    { name: 'login', icon: 'lock', label: t.value.signIn, shown: !session.authenticated },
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
  <div class="shell">
    <aside class="sidebar" :aria-label="t.sections">
      <RouterLink
        class="brand-mark-link"
        :to="{ name: !session.authenticated && libraryAvailable ? 'library' : 'catalog' }"
        :aria-label="productDisplayName"
        :title="productDisplayName"
      >
        <img class="brand-mark" src="/logo.svg" alt="" width="38" height="38" />
      </RouterLink>
      <div class="sidebar-rule"></div>
      <nav v-if="hasSections" class="side-nav" :aria-label="t.sections">
        <RouterLink
          v-for="section in sections"
          :key="section.name"
          :class="{ chosen: route.name === section.name }"
          :to="{ name: section.name }"
          :aria-label="section.label"
          :title="section.label"
          @pointerenter="section.load && warm(section.load)"
          @focus="section.load && warm(section.load)"
        >
          <Icon :name="section.icon" :size="21" />
          <span class="side-nav-label">{{ section.label }}</span>
        </RouterLink>
      </nav>
      <div class="sidebar-spacer"></div>
      <div class="side-preferences">
        <button class="side-action" :aria-label="languages[nextLanguage].name" :title="languages[nextLanguage].name" @click="session.toggleLanguage">
          <span class="language-mark">{{ language.toUpperCase() }}</span>
        </button>
        <button class="side-action" :aria-label="theme === 'dark' ? t.light : t.dark" :title="theme === 'dark' ? t.light : t.dark" @click="session.toggleTheme">
          <Icon :name="theme === 'dark' ? 'sun' : 'moon'" />
        </button>
        <button v-if="session.signedIn" class="side-action danger" :aria-label="t.logout" :title="t.logout" :disabled="session.busy" @click="requestLogout">
          <Icon name="logout" />
        </button>
      </div>
      <div class="sidebar-glow"></div>
    </aside>

    <main class="main-shell">
      <div class="mobile-brand">
        <img class="brand-mark" src="/logo.svg" alt="" width="30" height="30" />
        <span>{{ productDisplayName }}</span>
      </div>
      <div v-if="systemNotice" class="notice" role="alert">
        {{
          session.connectionError
            ? session.current?.mode.ish
              ? t.ishConnectionLost
              : t.connectionLost
            : session.error
        }}
      </div>
      <div v-if="!session.current && !systemNotice" class="welcome">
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
        <DebugView v-else-if="session.current.mode.debug && route.name === 'debug'" :state="session.current" :system-notice="systemNotice" />
        <StoreAdminView v-else-if="session.current.mode.storeAdmin && route.name === 'storeAdmin'" />
        <LoginView
          v-else-if="!session.authenticated && !(libraryAvailable && (route.name === 'library' || route.name === 'catalog'))"
          :session="session"
        />
        <KeepAlive
          v-else-if="route.name !== 'login' && route.name !== 'debug'"
          :key="session.current.account?.id ?? (session.current.mode.service ? 'service' : 'local')"
          exclude="ProfileView"
        >
          <ProfileView v-if="workspace === 'profile'" :state="session.current" :logging-out="session.busy" @logout="requestLogout" />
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
          <div class="workspace" aria-busy="true"><div class="panel skeleton form-skeleton"></div></div>
        </template>
      </Suspense>
      <footer class="app-footer">
        <span>
          {{ productDisplayName }} v{{ version }}
          <span v-if="commit" class="commit"><a :href="commitUrl" target="_blank" rel="noopener noreferrer">{{ commit }}</a></span>
        </span>
        <span aria-hidden="true">·</span>
        <a :href="repositoryUrl" target="_blank" rel="noopener noreferrer">GitHub</a>
      </footer>
    </main>
    <MessageDialog v-if="session.actionError && !confirmingLogout" :code="session.actionError" @close="session.actionError = ''" />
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

<style>
.shell {
  width: 100%;
  min-height: 100vh;
  max-width: none;
  margin: 0;
  padding: 18px 22px 18px 18px;
  display: grid;
  grid-template-columns: 76px minmax(0, 1fr);
  gap: 22px;
  align-items: start;
}
.sidebar {
  position: sticky;
  top: 18px;
  height: calc(100vh - 36px);
  min-height: 430px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 13px;
  padding: 13px 9px;
  border: 1px solid color-mix(in srgb, var(--text) 10%, transparent);
  border-radius: 25px;
  background: color-mix(in srgb, var(--surface) 72%, transparent);
  box-shadow: 0 18px 55px #00000020, inset 0 1px 0 #ffffff20;
  backdrop-filter: blur(24px) saturate(145%);
  -webkit-backdrop-filter: blur(24px) saturate(145%);
  overflow: visible;
  z-index: 20;
}
.brand-mark-link {
  width: 48px;
  height: 48px;
  min-height: 48px;
  padding: 5px;
  border-radius: 16px;
  background: linear-gradient(145deg, #8b5cf6, #2563eb 55%, #06b6d4);
  box-shadow: 0 7px 22px #6847dc55;
}
.brand-mark { width: 100%; height: 100%; object-fit: contain; }
.sidebar-rule { width: 34px; height: 1px; background: var(--subtle-line); }
.side-nav { width: 100%; display: flex; flex-direction: column; align-items: center; gap: 8px; }
.side-nav a, .side-action {
  width: 48px;
  min-width: 48px;
  height: 48px;
  min-height: 48px;
  padding: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 16px;
  color: var(--muted);
  background: transparent;
  border: 1px solid transparent;
  text-decoration: none;
  transition: background .18s ease, color .18s ease, transform .18s ease, border-color .18s ease;
  position: relative;
}
.side-nav a:hover, .side-action:hover { background: color-mix(in srgb, var(--primary) 12%, var(--surface)); color: var(--text); transform: translateY(-1px); }
.side-nav a.chosen {
  color: white;
  background: linear-gradient(145deg, #8b5cf6, #536dfe 60%, #278bd8);
  box-shadow: 0 8px 24px #6651dc55, inset 0 1px 0 #ffffff55;
}
.side-nav a.chosen::before { content: ''; position: absolute; left: -10px; width: 3px; height: 22px; border-radius: 5px; background: #8b7bff; }
.side-nav-label { position: absolute; left: 58px; top: 50%; transform: translateY(-50%) translateX(-4px); opacity: 0; pointer-events: none; white-space: nowrap; padding: 7px 10px; border-radius: 9px; color: var(--text); background: var(--surface); border: 1px solid var(--subtle-line); box-shadow: var(--shadow); font-size: 12px; transition: .15s ease; z-index: 30; }
.side-nav a:hover .side-nav-label, .side-nav a:focus-visible .side-nav-label { opacity: 1; transform: translateY(-50%) translateX(0); }
.sidebar-spacer { flex: 1; }
.side-preferences { display: flex; flex-direction: column; align-items: center; gap: 7px; }
.side-action.danger { color: var(--danger); }
.language-mark { font-size: 11px; font-weight: 800; letter-spacing: .5px; }
.sidebar-glow { position: absolute; inset: auto -1px 8% -1px; height: 100px; border-radius: 50%; background: #7455ff18; filter: blur(24px); pointer-events: none; z-index: -1; }
.main-shell { min-width: 0; width: 100%; max-width: 1440px; margin: 0 auto; display: flex; flex-direction: column; min-height: calc(100vh - 36px); }
.mobile-brand { display: none; align-items: center; gap: 10px; padding: 5px 0 18px; font-size: 19px; font-weight: 800; letter-spacing: -.5px; }
.app-footer { margin-top: auto; padding: 26px 4px 5px; }
@media (max-width: 700px) {
  .shell { grid-template-columns: 58px minmax(0, 1fr); gap: 11px; padding: 10px 10px 10px 8px; }
  .sidebar { top: 10px; height: calc(100dvh - 20px); min-height: 350px; padding: 10px 4px; gap: 10px; border-radius: 19px; }
  .brand-mark-link, .side-nav a, .side-action { width: 42px; min-width: 42px; height: 42px; min-height: 42px; border-radius: 14px; }
  .brand-mark-link { padding: 4px; }
  .side-nav { gap: 6px; }
  .main-shell { min-height: calc(100dvh - 20px); }
  .mobile-brand { display: flex; }
  .mobile-brand .brand-mark { width: 30px; height: 30px; }
  .side-nav-label { left: 49px; }
}
@media (max-width: 380px) {
  .shell { grid-template-columns: 52px minmax(0, 1fr); gap: 8px; padding-left: 6px; padding-right: 7px; }
  .sidebar { padding-left: 3px; padding-right: 3px; }
  .brand-mark-link, .side-nav a, .side-action { width: 40px; min-width: 40px; height: 40px; min-height: 40px; }
}
</style>
