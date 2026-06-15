<script setup lang="ts">
import { RouterLink, RouterView } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'

const { t } = useI18n()
const auth = useAuthStore()
</script>

<template>
  <div class="admin-layout">
    <aside class="sidebar">
      <h2>{{ t('admin.panel') }}</h2>
      <nav>
        <RouterLink to="/admin">{{ t('admin.dashboard') }}</RouterLink>
        <RouterLink v-if="auth.canManageUsers" to="/admin/users">{{ t('admin.users') }}</RouterLink>
        <RouterLink to="/admin/history">{{ t('admin.history') }}</RouterLink>
        <RouterLink v-if="auth.user?.role === 'administrator'" to="/admin/settings">{{ t('admin.settings') }}</RouterLink>
        <RouterLink v-if="auth.user?.role === 'administrator'" to="/admin/networks">{{ t('admin.networks') }}</RouterLink>
        <RouterLink to="/admin/logs">{{ t('admin.logs') }}</RouterLink>
      </nav>
    </aside>
    <div class="admin-content">
      <RouterView />
    </div>
  </div>
</template>

<style scoped>
.admin-layout {
  display: flex;
  max-width: 1400px;
  margin: 0 auto;
  padding: 0 1.5rem;
  gap: 2rem;
  min-height: calc(100vh - 200px);
}

.sidebar {
  width: 220px;
  flex-shrink: 0;
}

.sidebar h2 {
  font-size: 1rem;
  color: var(--text-muted);
  text-transform: uppercase;
  letter-spacing: 0.05em;
  margin-bottom: 1rem;
}

.sidebar nav {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
}

.sidebar a {
  display: block;
  padding: 0.625rem 1rem;
  border-radius: 8px;
  color: var(--text-muted);
  text-decoration: none;
  transition: all 0.2s;
}

.sidebar a:hover,
.sidebar a.router-link-active {
  background: var(--bg-card);
  color: var(--primary);
}

.admin-content {
  flex: 1;
  min-width: 0;
}
</style>
