<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { api } from '@/api/client'
import type { AuditLog } from '@/types'

const { t, locale } = useI18n()
const logs = ref<AuditLog[]>([])
const loading = ref(true)

onMounted(async () => {
  logs.value = await api.getAuditLogs()
  loading.value = false
})
</script>

<template>
  <div>
    <h1>{{ t('admin.auditLog') }}</h1>
    <div v-if="loading" class="card">{{ t('common.loading') }}</div>
    <div v-else-if="logs.length === 0" class="card">{{ t('common.noRecords') }}</div>
    <div v-else class="card table-wrap">
      <table>
        <thead>
          <tr>
            <th>{{ t('common.date') }}</th>
            <th>{{ t('admin.action') }}</th>
            <th>{{ t('admin.details') }}</th>
            <th>{{ t('common.ip') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="log in logs" :key="log.id">
            <td>{{ new Date(log.created_at).toLocaleString(locale) }}</td>
            <td>{{ log.action }}</td>
            <td>{{ log.details }}</td>
            <td>{{ log.ip_address }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<style scoped>
h1 { margin-bottom: 1.5rem; }
.table-wrap { overflow-x: auto; }
</style>
