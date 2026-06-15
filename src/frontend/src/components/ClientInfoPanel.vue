<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { ClientInfo } from '@/types'
import CountryFlag from '@/components/icons/CountryFlag.vue'
import BrowserIcon from '@/components/icons/BrowserIcon.vue'
import OsIcon from '@/components/icons/OsIcon.vue'

defineProps<{
  info: ClientInfo
  loading?: boolean
}>()

const { t } = useI18n()
</script>

<template>
  <div class="client-info-panel" :class="{ loading }">
    <h3>{{ t('clientInfo.title') }}</h3>

    <div v-if="loading" class="skeleton-grid">
      <div v-for="i in 3" :key="i" class="skeleton-item" />
    </div>

    <div v-else class="info-grid">
      <div class="info-item ip-item">
        <span class="info-label">{{ t('clientInfo.ipAddress') }}</span>
        <div class="info-value">
          <img
            v-if="info.is_custom_network && info.network_icon"
            :src="info.network_icon"
            alt=""
            class="custom-icon"
          />
          <CountryFlag v-else-if="info.country_code" :code="info.country_code" :size="22" />
          <div class="ip-details">
            <span class="ip-addr">{{ info.ip }}</span>
            <span v-if="info.ipv6" class="ip-v6">{{ info.ipv6 }}</span>
            <span v-if="info.network_name" class="network-badge">{{ info.network_name }}</span>
            <span v-else-if="info.country_name" class="location-text">{{ info.country_name }}</span>
            <span v-if="info.isp" class="isp-text">{{ info.isp }}</span>
          </div>
        </div>
      </div>

      <div class="info-item">
        <span class="info-label">{{ t('clientInfo.browser') }}</span>
        <div class="info-value">
          <BrowserIcon :browser-key="info.browser_key" :size="22" />
          <span>{{ info.browser }}</span>
        </div>
      </div>

      <div class="info-item">
        <span class="info-label">{{ t('clientInfo.operatingSystem') }}</span>
        <div class="info-value">
          <OsIcon :os-key="info.os_key" :size="22" />
          <span>{{ info.os }}</span>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.client-info-panel {
  padding: 1.25rem 1.5rem;
  border-radius: 16px;
  background: var(--surface-glass);
  border: 1px solid var(--surface-glass-border);
  transition: opacity 0.3s;
}

.client-info-panel.loading {
  opacity: 0.7;
}

.client-info-panel h3 {
  font-size: 0.8rem;
  text-transform: uppercase;
  letter-spacing: 0.12em;
  color: var(--text-tertiary);
  margin-bottom: 1rem;
}

.info-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 1rem;
}

.info-item {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
}

.info-label {
  font-size: 0.7rem;
  color: var(--text-muted);
  text-transform: uppercase;
  letter-spacing: 0.06em;
}

.info-value {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  font-size: 0.9rem;
}

.custom-icon {
  width: 22px;
  height: 22px;
  object-fit: contain;
  border-radius: 4px;
}

.ip-details {
  display: flex;
  flex-direction: column;
  gap: 0.15rem;
}

.ip-addr {
  font-weight: 600;
  font-family: ui-monospace, monospace;
}

.ip-v6 {
  font-size: 0.75rem;
  color: var(--text-tertiary);
  font-family: ui-monospace, monospace;
}

.network-badge {
  font-size: 0.75rem;
  color: var(--accent-cyan);
  font-weight: 500;
}

.location-text {
  font-size: 0.8rem;
  color: var(--hero-subtitle);
}

.isp-text {
  font-size: 0.75rem;
  color: var(--text-muted);
}

.skeleton-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 1rem;
}

.skeleton-item {
  height: 48px;
  border-radius: 8px;
  background: linear-gradient(90deg, var(--overlay-1) 25%, var(--overlay-2) 50%, var(--overlay-1) 75%);
  background-size: 200% 100%;
  animation: shimmer 1.5s infinite;
}

@keyframes shimmer {
  0% { background-position: 200% 0; }
  100% { background-position: -200% 0; }
}
</style>
