<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { api } from '@/api/client'
import TestHistoryTable from '@/components/TestHistoryTable.vue'
import type { TestResult } from '@/types'

const tests = ref<TestResult[]>([])
const loading = ref(true)

onMounted(async () => {
  tests.value = await api.getAdminHistory()
  loading.value = false
})
</script>

<template>
  <div>
    <h1>История всех тестов</h1>
    <p class="hint">Полная статистика: итоговая скорость, средние по отрезкам, мин/макс, медиана и стабильность</p>
    <div v-if="loading" class="card">Загрузка...</div>
    <div v-else-if="tests.length === 0" class="card">Нет записей</div>
    <div v-else class="card">
      <TestHistoryTable :tests="tests" show-ip />
    </div>
  </div>
</template>

<style scoped>
h1 { margin-bottom: 0.5rem; }
.hint {
  color: var(--text-muted);
  font-size: 0.85rem;
  margin-bottom: 1.5rem;
}
</style>
