<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useLocaleStore } from '@/stores/locale'
import CountryFlag from '@/components/icons/CountryFlag.vue'
import { persistLocale, localeFlagCode, type LocaleCode } from '@/i18n'

const { compact = false } = defineProps<{
  compact?: boolean
}>()

const { locale } = useI18n()
const localeStore = useLocaleStore()

const options = computed(() => localeStore.enabledLocales)

function select(code: string) {
  if (!localeStore.isLocaleCode(code)) return
  locale.value = code
  persistLocale(code as LocaleCode)
}
</script>

<template>
  <div
    v-if="options.length > 1"
    class="locale-switcher"
    :class="{ 'locale-switcher--compact': compact }"
    role="group"
    aria-label="Language"
  >
    <button
      v-for="opt in options"
      :key="opt.code"
      type="button"
      class="locale-btn"
      :class="{ active: locale === opt.code }"
      :title="opt.native_name"
      :aria-label="opt.native_name"
      :aria-pressed="locale === opt.code"
      @click="select(opt.code)"
    >
      <CountryFlag
        :code="localeFlagCode(opt.code) ?? undefined"
        :size="22"
        :alt="opt.native_name"
      />
    </button>
  </div>
</template>

<style scoped>
.locale-switcher {
  display: flex;
  gap: 0.35rem;
  align-items: center;
}

.locale-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 0.2rem;
  border: 2px solid transparent;
  border-radius: 6px;
  background: transparent;
  cursor: pointer;
  transition: border-color 0.2s, background 0.2s, transform 0.15s;
  line-height: 0;
}

.locale-btn:hover {
  background: var(--overlay-hover);
  transform: translateY(-1px);
}

.locale-btn.active {
  border-color: var(--primary);
  background: color-mix(in srgb, var(--primary) 12%, transparent);
}

.locale-switcher--compact {
  gap: 0.2rem;
  padding: 0.2rem;
  border-radius: 999px;
  background: var(--overlay-1);
  border: 1px solid var(--overlay-border);
}

.locale-switcher--compact .locale-btn {
  padding: 0.15rem;
  border-radius: 999px;
  border-width: 1.5px;
}

.locale-switcher--compact .locale-btn:hover {
  transform: none;
}

.locale-btn :deep(.country-flag) {
  border-radius: 3px;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.35);
}
</style>
