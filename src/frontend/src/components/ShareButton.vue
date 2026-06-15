<script setup lang="ts">
import { ref, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { api } from '@/api/client'

const props = defineProps<{
  resultId: string
  compact?: boolean
}>()

const { t, locale } = useI18n()

const loading = ref(false)
const error = ref('')
const link = ref<{ url: string; expiresAt: string } | null>(null)
const copied = ref(false)

const expiresLabel = computed(() => {
  if (!link.value) return ''
  return new Date(link.value.expiresAt).toLocaleString(locale.value, {
    day: 'numeric',
    month: 'long',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
})

async function createShare() {
  if (!props.resultId) return
  loading.value = true
  error.value = ''
  copied.value = false
  try {
    const share = await api.createShare(props.resultId)
    link.value = {
      url: `${window.location.origin}/share/${share.token}`,
      expiresAt: share.expires_at,
    }
  } catch {
    error.value = t('share.createError')
  } finally {
    loading.value = false
  }
}

async function copyLink() {
  if (!link.value) return
  try {
    await navigator.clipboard.writeText(link.value.url)
    copied.value = true
    setTimeout(() => { copied.value = false }, 2000)
  } catch {
    error.value = t('share.copyError')
  }
}
</script>

<template>
  <div class="share-block" :class="{ compact }">
    <button
      v-if="!link"
      type="button"
      class="share-btn"
      :disabled="loading || !resultId"
      @click="createShare"
    >
      {{ loading ? t('common.creating') : t('share.share') }}
    </button>

    <div v-else class="share-result">
      <div class="share-url-row">
        <input :value="link.url" readonly class="share-url" @focus="($event.target as HTMLInputElement).select()" />
        <button type="button" class="copy-btn" @click="copyLink">
          {{ copied ? t('common.copied') : t('common.copy') }}
        </button>
      </div>
      <p class="expires-note">
        {{ t('share.expiresNote', { date: expiresLabel }) }}
      </p>
    </div>

    <p v-if="error" class="share-error">{{ error }}</p>
  </div>
</template>

<style scoped>
.share-block {
  margin-top: 1rem;
}

.share-block.compact {
  margin-top: 0;
}

.share-btn {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  padding: 0.55rem 1.1rem;
  border: 1px solid color-mix(in srgb, var(--primary) 40%, transparent);
  border-radius: 10px;
  background: color-mix(in srgb, var(--primary) 12%, transparent);
  color: var(--primary);
  font-size: 0.9rem;
  font-weight: 600;
  cursor: pointer;
  transition: background 0.2s;
}

.share-btn:hover:not(:disabled) {
  background: color-mix(in srgb, var(--primary) 22%, transparent);
}

.share-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.share-result {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.share-url-row {
  display: flex;
  gap: 0.5rem;
}

.share-url {
  flex: 1;
  min-width: 0;
  padding: 0.5rem 0.75rem;
  border: 1px solid var(--overlay-border-strong);
  border-radius: 8px;
  background: var(--overlay-1);
  color: var(--text);
  font-size: 0.8rem;
  font-family: ui-monospace, monospace;
}

.copy-btn {
  flex-shrink: 0;
  padding: 0.5rem 0.9rem;
  border: none;
  border-radius: 8px;
  background: var(--primary);
  color: #fff;
  font-size: 0.85rem;
  font-weight: 600;
  cursor: pointer;
}

.expires-note {
  font-size: 0.8rem;
  color: var(--hero-subtitle);
  margin: 0;
}

.expires-note strong {
  color: var(--accent-amber);
  font-weight: 600;
}

.share-error {
  color: var(--color-low);
  font-size: 0.85rem;
  margin: 0.35rem 0 0;
}

.compact .share-url-row {
  flex-direction: column;
}

.compact .copy-btn {
  width: 100%;
}
</style>
