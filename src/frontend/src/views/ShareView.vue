<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute, RouterLink } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { api, ApiError } from '@/api/client'
import SharedResultCard from '@/components/SharedResultCard.vue'
import type { SharedResult } from '@/types'

const { t } = useI18n()
const route = useRoute()
const loading = ref(true)
const error = ref('')
const expired = ref(false)
const data = ref<SharedResult | null>(null)

onMounted(async () => {
  const token = route.params.token as string
  try {
    data.value = await api.getSharedResult(token)
  } catch (e) {
    if (e instanceof ApiError) {
      if (e.status === 410) {
        expired.value = true
        error.value = t('share.expired')
      } else if (e.status === 404) {
        error.value = t('share.linkNotFound')
      } else {
        error.value = e.message
      }
    } else {
      error.value = t('share.loadError')
    }
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <div class="share-page">
    <div class="top-bar">
      <RouterLink to="/" class="home-link">
        <img src="/logo.svg" alt="" class="home-link-icon" width="24" height="24" />
        SpeedTest Web
      </RouterLink>
    </div>

    <div v-if="loading" class="state card">{{ t('common.loading') }}</div>

    <div v-else-if="error" class="state card error-card">
      <h1>{{ expired ? t('share.invalidTitle') : t('common.error') }}</h1>
      <p>{{ error }}</p>
      <RouterLink to="/" class="btn btn-primary">{{ t('share.runOwnTest') }}</RouterLink>
    </div>

    <SharedResultCard
      v-else-if="data"
      :result="data.result"
      :expires-at="data.expires_at"
      :shared-at="data.shared_at"
    />
  </div>
</template>

<style scoped>
.share-page {
  max-width: 960px;
  margin: 0 auto;
  padding: 1.5rem;
}

.top-bar {
  margin-bottom: 1.5rem;
}

.home-link {
  display: inline-flex;
  align-items: center;
  gap: 0.5rem;
  color: var(--text-muted);
  text-decoration: none;
  font-size: 0.9rem;
  font-weight: 600;
}

.home-link-icon {
  display: block;
  flex-shrink: 0;
  object-fit: contain;
}

.home-link:hover {
  color: var(--primary);
}

.state {
  text-align: center;
  padding: 3rem 2rem;
}

.error-card h1 {
  margin-bottom: 0.75rem;
}

.error-card p {
  color: var(--text-muted);
  margin-bottom: 1.5rem;
}
</style>
