<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { useMediaQuery } from '@/composables/useMediaQuery'
import LocaleSwitcher from '@/components/LocaleSwitcher.vue'
import ThemeToggle from '@/components/ThemeToggle.vue'

const { t } = useI18n()
const auth = useAuthStore()
const router = useRouter()
const route = useRoute()

const isDesktop = useMediaQuery('(min-width: 900px)')
const menuOpen = ref(false)

const navLinks = computed(() => {
  const links = [
    { to: '/', label: t('nav.test'), exact: true },
    { to: '/about', label: t('nav.about') },
  ]
  if (auth.isAuthenticated) {
    links.push({ to: '/history', label: t('nav.history') })
    links.push({ to: '/profile', label: t('nav.profile') })
  }
  if (auth.isAdmin) {
    links.push({ to: '/admin', label: t('nav.admin') })
  }
  return links
})

const activePageLabel = computed(() => {
  const current = navLinks.value.find((link) => isActive(link))
  return current?.label ?? t('nav.test')
})

function isActive(link: { to: string; exact?: boolean }) {
  if (link.exact) return route.path === link.to
  return route.path === link.to || route.path.startsWith(`${link.to}/`)
}

function closeMenu() {
  menuOpen.value = false
}

function toggleMenu() {
  menuOpen.value = !menuOpen.value
}

async function handleLogout() {
  closeMenu()
  await auth.logout()
  if (router.currentRoute.value.path.startsWith('/admin')) {
    await router.push({ name: 'home' })
  }
}

function onKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape' && menuOpen.value) {
    closeMenu()
  }
}

watch(() => route.fullPath, closeMenu)

watch(isDesktop, (desktop) => {
  if (desktop) closeMenu()
})

watch(menuOpen, (open) => {
  document.body.style.overflow = open ? 'hidden' : ''
})

onMounted(() => {
  window.addEventListener('keydown', onKeydown)
})

onUnmounted(() => {
  window.removeEventListener('keydown', onKeydown)
  document.body.style.overflow = ''
})
</script>

<template>
  <header class="app-header" :class="{ 'app-header--menu-open': menuOpen }">
    <div class="header-bar">
      <div class="container header-inner">
        <RouterLink to="/" class="brand" @click="closeMenu">
          <span class="brand-mark" aria-hidden="true">
            <img src="/logo.svg" alt="" class="brand-icon" width="32" height="32" />
          </span>
          <span class="brand-copy">
            <span class="brand-name">SpeedTest</span>
            <span class="brand-tag">Web</span>
          </span>
        </RouterLink>

        <p v-if="!isDesktop" class="mobile-page-title">{{ activePageLabel }}</p>

        <nav v-if="isDesktop" class="desktop-nav" :aria-label="t('nav.main')">
          <RouterLink
            v-for="link in navLinks"
            :key="link.to"
            :to="link.to"
            class="nav-link"
            :class="{ active: isActive(link) }"
          >
            {{ link.label }}
          </RouterLink>
        </nav>

        <div class="header-actions">
          <div v-if="isDesktop" class="actions-desktop">
            <LocaleSwitcher compact />
            <ThemeToggle variant="inline" />
            <RouterLink
              v-if="!auth.isAuthenticated"
              to="/login"
              class="btn-login"
            >
              {{ t('nav.login') }}
            </RouterLink>
            <button
              v-else
              type="button"
              class="btn-logout"
              @click="handleLogout"
            >
              {{ t('nav.logout') }}
            </button>
          </div>

          <button
            v-else
            type="button"
            class="menu-toggle"
            :aria-expanded="menuOpen"
            :aria-label="menuOpen ? t('nav.menuClose') : t('nav.menuOpen')"
            @click="toggleMenu"
          >
            <span class="menu-toggle-box" :class="{ open: menuOpen }">
              <span class="menu-line" />
              <span class="menu-line" />
              <span class="menu-line" />
            </span>
          </button>
        </div>
      </div>
    </div>

    <Teleport to="body">
      <Transition name="mobile-backdrop">
        <button
          v-if="menuOpen && !isDesktop"
          type="button"
          class="mobile-backdrop"
          :aria-label="t('nav.menuClose')"
          @click="closeMenu"
        />
      </Transition>

      <Transition name="mobile-drawer">
        <aside
          v-if="menuOpen && !isDesktop"
          class="mobile-drawer"
          role="dialog"
          :aria-label="t('nav.main')"
        >
          <div class="drawer-header">
            <span class="drawer-title">{{ t('nav.menu') }}</span>
            <button
              type="button"
              class="drawer-close"
              :aria-label="t('nav.menuClose')"
              @click="closeMenu"
            >
              <svg viewBox="0 0 24 24" width="20" height="20" fill="none" aria-hidden="true">
                <path d="M6 6l12 12M18 6L6 18" stroke="currentColor" stroke-width="2" stroke-linecap="round" />
              </svg>
            </button>
          </div>

          <nav class="mobile-nav">
            <RouterLink
              v-for="link in navLinks"
              :key="`mobile-${link.to}`"
              :to="link.to"
              class="mobile-link"
              :class="{ active: isActive(link) }"
              @click="closeMenu"
            >
              <span class="mobile-link-text">{{ link.label }}</span>
              <svg class="mobile-link-chevron" viewBox="0 0 24 24" width="18" height="18" fill="none" aria-hidden="true">
                <path d="M9 6l6 6-6 6" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" />
              </svg>
            </RouterLink>
          </nav>

          <div class="mobile-tools">
            <div class="mobile-tools-row">
              <span class="mobile-tools-label">{{ t('theme.label') }}</span>
              <ThemeToggle variant="inline" />
            </div>
            <div class="mobile-tools-row">
              <span class="mobile-tools-label">{{ t('nav.language') }}</span>
              <LocaleSwitcher compact />
            </div>
          </div>

          <div class="mobile-footer">
            <RouterLink
              v-if="!auth.isAuthenticated"
              to="/login"
              class="mobile-auth-btn mobile-auth-btn--primary"
              @click="closeMenu"
            >
              {{ t('nav.login') }}
            </RouterLink>
            <button
              v-else
              type="button"
              class="mobile-auth-btn mobile-auth-btn--secondary"
              @click="handleLogout"
            >
              {{ t('nav.logout') }}
            </button>
          </div>
        </aside>
      </Transition>
    </Teleport>
  </header>
</template>

<style scoped>
.app-header {
  position: sticky;
  top: 0;
  z-index: 200;
}

.header-bar {
  background: var(--surface-glass);
  backdrop-filter: blur(20px) saturate(1.4);
  -webkit-backdrop-filter: blur(20px) saturate(1.4);
  border-bottom: 1px solid var(--surface-glass-border);
  box-shadow:
    0 1px 0 color-mix(in srgb, var(--text) 4%, transparent) inset,
    0 8px 32px color-mix(in srgb, var(--bg) 35%, transparent);
}

.app-header--menu-open .header-bar {
  border-bottom-color: transparent;
}

.container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 1rem;
}

.header-inner {
  display: grid;
  grid-template-columns: auto 1fr auto;
  align-items: center;
  gap: 0.75rem;
  min-height: 3.5rem;
}

.brand {
  display: flex;
  align-items: center;
  gap: 0.55rem;
  text-decoration: none;
  color: var(--text);
  min-width: 0;
  max-width: 100%;
}

.brand-mark {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 2.25rem;
  height: 2.25rem;
  flex-shrink: 0;
  border-radius: 10px;
  background: linear-gradient(
    145deg,
    color-mix(in srgb, var(--primary) 18%, transparent),
    color-mix(in srgb, var(--accent-violet) 12%, transparent)
  );
  border: 1px solid color-mix(in srgb, var(--primary) 22%, transparent);
  box-shadow: 0 4px 14px color-mix(in srgb, var(--primary) 16%, transparent);
}

.brand-icon {
  display: block;
  width: 1.5rem;
  height: 1.5rem;
  object-fit: contain;
}

.brand-copy {
  display: flex;
  align-items: center;
  gap: 0.3rem;
  min-width: 0;
}

.brand-name {
  font-size: 0.95rem;
  font-weight: 800;
  letter-spacing: -0.03em;
  line-height: 1;
  white-space: nowrap;
}

.brand-tag {
  display: none;
  font-size: 0.62rem;
  font-weight: 700;
  letter-spacing: 0.12em;
  text-transform: uppercase;
  color: var(--accent-cyan);
  padding: 0.12rem 0.38rem;
  border-radius: 999px;
  background: color-mix(in srgb, var(--accent-cyan) 12%, transparent);
  border: 1px solid color-mix(in srgb, var(--accent-cyan) 22%, transparent);
  white-space: nowrap;
}

.mobile-page-title {
  justify-self: center;
  margin: 0;
  font-size: 0.8125rem;
  font-weight: 600;
  color: var(--text-muted);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 100%;
  padding: 0 0.25rem;
}

.desktop-nav {
  display: flex;
  align-items: center;
  gap: 0.25rem;
  justify-self: center;
  padding: 0.25rem;
  border-radius: 999px;
  background: var(--overlay-1);
  border: 1px solid var(--overlay-border);
}

.nav-link {
  display: inline-flex;
  align-items: center;
  padding: 0.5rem 0.9rem;
  border-radius: 999px;
  font-size: 0.875rem;
  font-weight: 600;
  color: var(--text-muted);
  text-decoration: none;
  white-space: nowrap;
  transition: color 0.2s ease, background 0.2s ease, box-shadow 0.2s ease;
}

.nav-link:hover {
  color: var(--text);
  background: var(--overlay-hover);
  text-decoration: none;
}

.nav-link.active {
  color: var(--text);
  background: color-mix(in srgb, var(--primary) 16%, transparent);
  box-shadow:
    0 0 0 1px color-mix(in srgb, var(--primary) 24%, transparent) inset,
    0 4px 12px color-mix(in srgb, var(--primary) 12%, transparent);
}

.header-actions {
  display: flex;
  align-items: center;
  justify-self: end;
}

.actions-desktop {
  display: flex;
  align-items: center;
  gap: 0.65rem;
}

.btn-login,
.btn-logout {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  height: 2.25rem;
  padding: 0 1rem;
  border-radius: 999px;
  font-size: 0.8125rem;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.2s ease;
  white-space: nowrap;
}

.btn-login {
  color: #fff;
  text-decoration: none;
  background: linear-gradient(135deg, var(--primary) 0%, color-mix(in srgb, var(--accent-violet) 55%, var(--primary)) 100%);
  box-shadow: 0 4px 16px color-mix(in srgb, var(--primary) 28%, transparent);
}

.btn-login:hover {
  transform: translateY(-1px);
  box-shadow: 0 6px 20px color-mix(in srgb, var(--primary) 36%, transparent);
  text-decoration: none;
}

.btn-logout {
  color: var(--text-muted);
  background: var(--overlay-1);
  border: 1px solid var(--overlay-border);
}

.btn-logout:hover {
  color: var(--text);
  background: var(--overlay-hover);
  border-color: var(--overlay-border-strong);
}

.menu-toggle {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 2.5rem;
  height: 2.5rem;
  padding: 0;
  border: 1px solid var(--overlay-border);
  border-radius: 12px;
  background: var(--overlay-1);
  cursor: pointer;
  transition: background 0.2s ease, border-color 0.2s ease;
}

.menu-toggle:hover {
  background: var(--overlay-hover);
  border-color: var(--overlay-border-strong);
}

.menu-toggle-box {
  position: relative;
  width: 1.125rem;
  height: 0.875rem;
}

.menu-line {
  position: absolute;
  left: 0;
  width: 100%;
  height: 2px;
  border-radius: 999px;
  background: var(--text);
  transition: transform 0.25s ease, opacity 0.2s ease, top 0.25s ease;
}

.menu-line:nth-child(1) { top: 0; }
.menu-line:nth-child(2) { top: 50%; transform: translateY(-50%); }
.menu-line:nth-child(3) { bottom: 0; }

.menu-toggle-box.open .menu-line:nth-child(1) {
  top: 50%;
  transform: translateY(-50%) rotate(45deg);
}

.menu-toggle-box.open .menu-line:nth-child(2) {
  opacity: 0;
}

.menu-toggle-box.open .menu-line:nth-child(3) {
  bottom: 50%;
  transform: translateY(50%) rotate(-45deg);
}

.mobile-backdrop {
  position: fixed;
  inset: 0;
  z-index: 280;
  border: none;
  padding: 0;
  background: color-mix(in srgb, var(--bg) 62%, transparent);
  backdrop-filter: blur(6px);
  -webkit-backdrop-filter: blur(6px);
  cursor: pointer;
}

.mobile-drawer {
  position: fixed;
  top: 0;
  right: 0;
  bottom: 0;
  z-index: 290;
  width: min(100vw, 22rem);
  display: flex;
  flex-direction: column;
  padding: 1rem 1rem calc(1rem + env(safe-area-inset-bottom, 0px));
  background: var(--bg-card);
  border-left: 1px solid var(--surface-glass-border);
  box-shadow: -16px 0 48px color-mix(in srgb, var(--bg) 55%, transparent);
  overflow-y: auto;
}

.drawer-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  margin-bottom: 1rem;
  padding-bottom: 0.85rem;
  border-bottom: 1px solid var(--overlay-border);
}

.drawer-title {
  font-size: 0.72rem;
  font-weight: 700;
  letter-spacing: 0.14em;
  text-transform: uppercase;
  color: var(--text-muted);
}

.drawer-close {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 2.25rem;
  height: 2.25rem;
  padding: 0;
  border: 1px solid var(--overlay-border);
  border-radius: 10px;
  background: var(--overlay-1);
  color: var(--text-muted);
  cursor: pointer;
  transition: background 0.2s ease, color 0.2s ease;
}

.drawer-close:hover {
  background: var(--overlay-hover);
  color: var(--text);
}

.mobile-nav {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
}

.mobile-link {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  min-height: 3rem;
  padding: 0 0.9rem;
  border-radius: 14px;
  font-size: 1rem;
  font-weight: 600;
  color: var(--text-muted);
  text-decoration: none;
  transition: background 0.2s ease, color 0.2s ease;
}

.mobile-link:hover {
  color: var(--text);
  background: var(--overlay-hover);
  text-decoration: none;
}

.mobile-link.active {
  color: var(--text);
  background: color-mix(in srgb, var(--primary) 14%, transparent);
  box-shadow: 0 0 0 1px color-mix(in srgb, var(--primary) 22%, transparent) inset;
}

.mobile-link-chevron {
  flex-shrink: 0;
  opacity: 0.35;
}

.mobile-link.active .mobile-link-chevron {
  opacity: 0.7;
  color: var(--primary);
}

.mobile-tools {
  display: flex;
  flex-direction: column;
  gap: 0.85rem;
  margin-top: auto;
  padding-top: 1rem;
  border-top: 1px solid var(--overlay-border);
}

.mobile-tools-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
}

.mobile-tools-label {
  font-size: 0.8125rem;
  font-weight: 600;
  color: var(--text-muted);
}

.mobile-footer {
  margin-top: 1rem;
}

.mobile-auth-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  min-height: 3rem;
  border-radius: 14px;
  font-size: 0.9375rem;
  font-weight: 600;
  text-decoration: none;
  cursor: pointer;
  transition: all 0.2s ease;
}

.mobile-auth-btn--primary {
  color: #fff;
  background: linear-gradient(135deg, var(--primary) 0%, color-mix(in srgb, var(--accent-violet) 55%, var(--primary)) 100%);
  box-shadow: 0 8px 24px color-mix(in srgb, var(--primary) 24%, transparent);
}

.mobile-auth-btn--secondary {
  color: var(--text);
  background: var(--overlay-1);
  border: 1px solid var(--overlay-border);
}

.mobile-backdrop-enter-active,
.mobile-backdrop-leave-active {
  transition: opacity 0.25s ease;
}

.mobile-backdrop-enter-from,
.mobile-backdrop-leave-to {
  opacity: 0;
}

.mobile-drawer-enter-active,
.mobile-drawer-leave-active {
  transition: transform 0.3s cubic-bezier(0.22, 1, 0.36, 1);
}

.mobile-drawer-enter-from,
.mobile-drawer-leave-to {
  transform: translateX(100%);
}

@media (min-width: 400px) {
  .brand-tag {
    display: inline-flex;
  }
}

@media (min-width: 900px) {
  .container {
    padding: 0 1.5rem;
  }

  .header-inner {
    display: flex;
    justify-content: space-between;
    min-height: 4.25rem;
    gap: 1rem;
  }

  .mobile-page-title {
    display: none;
  }
}

@media (max-width: 359px) {
  .brand-copy {
    display: none;
  }
}
</style>
