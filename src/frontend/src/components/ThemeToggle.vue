<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useThemeStore, type ThemeMode } from '@/stores/theme'

const { variant = 'floating' } = defineProps<{
  variant?: 'floating' | 'inline'
}>()

const { t } = useI18n()
const theme = useThemeStore()

function select(mode: ThemeMode) {
  theme.setTheme(mode)
}
</script>

<template>
  <Teleport v-if="variant === 'floating'" to="body">
    <div
      class="theme-toggle"
      role="group"
      :aria-label="t('theme.label')"
    >
      <div class="theme-track">
        <div class="theme-thumb" :class="theme.mode" aria-hidden="true" />
        <button
          type="button"
          class="theme-btn"
          :class="{ active: theme.mode === 'light' }"
          :aria-label="t('theme.light')"
          :aria-pressed="theme.mode === 'light'"
          @click="select('light')"
        >
          <svg class="theme-icon sun" viewBox="0 0 24 24" fill="none" aria-hidden="true">
            <circle cx="12" cy="12" r="4.5" stroke="currentColor" stroke-width="1.75" />
            <path
              d="M12 2.5v2.25M12 19.25V21.5M4.22 4.22l1.59 1.59M18.19 18.19l1.59 1.59M2.5 12h2.25M19.25 12H21.5M4.22 19.78l1.59-1.59M18.19 5.81l1.59-1.59"
              stroke="currentColor"
              stroke-width="1.75"
              stroke-linecap="round"
            />
          </svg>
        </button>
        <button
          type="button"
          class="theme-btn"
          :class="{ active: theme.mode === 'dark' }"
          :aria-label="t('theme.dark')"
          :aria-pressed="theme.mode === 'dark'"
          @click="select('dark')"
        >
          <svg class="theme-icon moon" viewBox="0 0 24 24" fill="none" aria-hidden="true">
            <path
              d="M20.5 14.5A8.5 8.5 0 0 1 9.5 3.5 8.5 8.5 0 1 0 20.5 14.5Z"
              stroke="currentColor"
              stroke-width="1.75"
              stroke-linejoin="round"
            />
          </svg>
        </button>
      </div>
    </div>
  </Teleport>
  <div
    v-else
    class="theme-toggle theme-toggle--inline"
    role="group"
    :aria-label="t('theme.label')"
  >
    <div class="theme-track">
      <div class="theme-thumb" :class="theme.mode" aria-hidden="true" />
      <button
        type="button"
        class="theme-btn"
        :class="{ active: theme.mode === 'light' }"
        :aria-label="t('theme.light')"
        :aria-pressed="theme.mode === 'light'"
        @click="select('light')"
      >
        <svg class="theme-icon sun" viewBox="0 0 24 24" fill="none" aria-hidden="true">
          <circle cx="12" cy="12" r="4.5" stroke="currentColor" stroke-width="1.75" />
          <path
            d="M12 2.5v2.25M12 19.25V21.5M4.22 4.22l1.59 1.59M18.19 18.19l1.59 1.59M2.5 12h2.25M19.25 12H21.5M4.22 19.78l1.59-1.59M18.19 5.81l1.59-1.59"
            stroke="currentColor"
            stroke-width="1.75"
            stroke-linecap="round"
          />
        </svg>
      </button>
      <button
        type="button"
        class="theme-btn"
        :class="{ active: theme.mode === 'dark' }"
        :aria-label="t('theme.dark')"
        :aria-pressed="theme.mode === 'dark'"
        @click="select('dark')"
      >
        <svg class="theme-icon moon" viewBox="0 0 24 24" fill="none" aria-hidden="true">
          <path
            d="M20.5 14.5A8.5 8.5 0 0 1 9.5 3.5 8.5 8.5 0 1 0 20.5 14.5Z"
            stroke="currentColor"
            stroke-width="1.75"
            stroke-linejoin="round"
          />
        </svg>
      </button>
    </div>
  </div>
</template>

<style scoped>
.theme-toggle {
  position: fixed;
  bottom: 1.5rem;
  right: 1.5rem;
  z-index: 9999;
}

.theme-toggle--inline {
  position: static;
  z-index: auto;
}

.theme-track {
  position: relative;
  display: grid;
  grid-template-columns: 1fr 1fr;
  align-items: center;
  width: 6.25rem;
  height: 3rem;
  padding: 0.35rem;
  border-radius: 999px;
  background: var(--bg-card);
  border: 1.5px solid var(--toggle-border);
  box-shadow:
    var(--toggle-shadow),
    0 0 0 1px var(--toggle-ring) inset;
  transition: border-color 0.35s ease, box-shadow 0.35s ease;
}

.theme-track:hover {
  border-color: var(--toggle-border-hover);
  box-shadow:
    var(--toggle-shadow-hover),
    0 0 0 1px var(--toggle-ring) inset;
}

.theme-thumb {
  position: absolute;
  top: 0.3rem;
  left: 0.3rem;
  width: calc(50% - 0.3rem);
  height: calc(100% - 0.6rem);
  border-radius: 999px;
  background: var(--toggle-thumb-bg);
  box-shadow: var(--toggle-thumb-shadow);
  transition: transform 0.45s cubic-bezier(0.34, 1.4, 0.64, 1);
  pointer-events: none;
}

.theme-thumb.dark {
  transform: translateX(100%);
}

.theme-btn {
  position: relative;
  z-index: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  height: 100%;
  padding: 0;
  border: none;
  border-radius: 999px;
  background: transparent;
  cursor: pointer;
  color: var(--toggle-icon);
  transition: color 0.3s ease, transform 0.2s ease;
}

.theme-btn:hover {
  transform: scale(1.08);
}

.theme-btn:not(.active) {
  color: var(--text-muted);
  opacity: 0.65;
}

.theme-btn.active {
  opacity: 1;
}

.theme-btn:first-child.active {
  color: #f59e0b;
}

.theme-btn:last-child.active {
  color: #93c5fd;
}

[data-theme='light'] .theme-btn:first-child.active {
  color: #d97706;
}

[data-theme='light'] .theme-btn:last-child.active {
  color: #6366f1;
}

.theme-btn.active .sun {
  filter: drop-shadow(0 0 6px rgba(251, 191, 36, 0.55));
}

.theme-btn.active .moon {
  filter: drop-shadow(0 0 6px rgba(147, 197, 253, 0.5));
}

.theme-icon {
  width: 1.35rem;
  height: 1.35rem;
  transition: transform 0.45s cubic-bezier(0.34, 1.4, 0.64, 1);
}

.theme-btn.active .sun {
  transform: rotate(45deg);
}

.theme-btn.active .moon {
  transform: rotate(-12deg);
}

.theme-toggle--inline .theme-track {
  width: 5.25rem;
  height: 2.25rem;
  padding: 0.25rem;
}

.theme-toggle--inline .theme-icon {
  width: 1.1rem;
  height: 1.1rem;
}

@media (max-width: 480px) {
  .theme-toggle:not(.theme-toggle--inline) {
    bottom: 1rem;
    right: 1rem;
  }

  .theme-toggle:not(.theme-toggle--inline) .theme-track {
    width: 5rem;
    height: 2.5rem;
  }
}
</style>
