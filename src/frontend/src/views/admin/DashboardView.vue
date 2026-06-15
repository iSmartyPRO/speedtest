<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { api } from '@/api/client'
import type { Statistics } from '@/types'

const { t } = useI18n()
const stats = ref<Statistics | null>(null)
const loading = ref(true)

onMounted(async () => {
  try {
    stats.value = await api.getDashboard()
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <div>
    <h1>{{ t('admin.dashboard') }}</h1>
    <div v-if="loading" class="card">{{ t('common.loading') }}</div>
    <div v-else-if="stats" class="stats-grid">
      <div class="stat-card card">
        <span class="stat-label">{{ t('admin.totalTests') }}</span>
        <span class="stat-value">{{ stats.total_tests }}</span>
      </div>
      <div class="stat-card card">
        <span class="stat-label">{{ t('admin.totalUsers') }}</span>
        <span class="stat-value">{{ stats.total_users }}</span>
      </div>
      <div class="stat-card card">
        <span class="stat-label">{{ t('admin.testsToday') }}</span>
        <span class="stat-value">{{ stats.tests_today }}</span>
      </div>
      <div class="stat-card card">
        <span class="stat-label">{{ t('admin.avgDownload') }}</span>
        <span class="stat-value">{{ stats.avg_download_mbps.toFixed(1) }} Mbps</span>
      </div>
      <div class="stat-card card">
        <span class="stat-label">{{ t('admin.avgUpload') }}</span>
        <span class="stat-value">{{ stats.avg_upload_mbps.toFixed(1) }} Mbps</span>
      </div>
      <div class="stat-card card">
        <span class="stat-label">{{ t('admin.avgPing') }}</span>
        <span class="stat-value">{{ stats.avg_ping_ms.toFixed(1) }} ms</span>
      </div>
    </div>
  </div>
</template>

<style scoped>
h1 {
  margin-bottom: 1.5rem;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
  gap: 1rem;
}

.stat-card {
  text-align: center;
}

.stat-label {
  display: block;
  font-size: 0.8rem;
  color: var(--text-muted);
  text-transform: uppercase;
  margin-bottom: 0.5rem;
}

.stat-value {
  font-size: 1.75rem;
  font-weight: 700;
}
</style>
