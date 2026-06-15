<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { api } from '@/api/client'
import TestHistoryTable from '@/components/TestHistoryTable.vue'
import type { TestResult } from '@/types'

const { t } = useI18n()
const tests = ref<TestResult[]>([])
const loading = ref(true)
const error = ref('')

onMounted(async () => {
  try {
    tests.value = await api.getHistory()
  } catch {
    error.value = t('history.loadError')
  } finally {
    loading.value = false
  }
})

async function exportCsv() {
  const csv = await api.exportHistory()
  const blob = new Blob([csv], { type: 'text/csv' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = 'history.csv'
  a.click()
  URL.revokeObjectURL(url)
}
</script>

<template>
  <div class="container">
    <div class="page-header">
      <div>
        <h1>{{ t('history.title') }}</h1>
        <p class="hint">{{ t('history.hint') }}</p>
      </div>
      <button class="btn btn-secondary" @click="exportCsv">{{ t('common.exportCsv') }}</button>
    </div>
    <p v-if="error" class="error">{{ error }}</p>
    <div v-if="loading" class="card">{{ t('common.loading') }}</div>
    <div v-else-if="tests.length === 0" class="card">{{ t('common.noRecords') }}</div>
    <div v-else class="card">
      <TestHistoryTable :tests="tests" show-share />
    </div>
  </div>
</template>

<style scoped>
.container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 1.5rem;
}

.page-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 1rem;
  margin-bottom: 1.5rem;
}

.hint {
  color: var(--text-muted);
  font-size: 0.85rem;
  margin-top: 0.25rem;
}

.table-wrap {
  overflow-x: auto;
}
</style>
