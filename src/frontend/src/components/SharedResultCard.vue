<script setup lang="ts">
import { computed } from 'vue'
import type { TestResult } from '@/types'
import { formatSpeed, formatMs } from '@/utils/stats'
import BrowserIcon from '@/components/icons/BrowserIcon.vue'
import OsIcon from '@/components/icons/OsIcon.vue'

const props = defineProps<{
  result: TestResult
  expiresAt?: string
  sharedAt?: string
}>()

const testedAt = computed(() =>
  props.result.created_at
    ? new Date(props.result.created_at).toLocaleString('ru')
    : '—',
)

function browserKey(name?: string) {
  const map: Record<string, string> = {
    Chrome: 'chrome', Firefox: 'firefox', Safari: 'safari', Edge: 'edge',
    Opera: 'opera', Brave: 'brave', Vivaldi: 'vivaldi', Yandex: 'yandex',
    'Samsung Internet': 'samsung', 'Internet Explorer': 'ie',
  }
  return map[name || ''] || 'unknown'
}

function osKey(name?: string) {
  const map: Record<string, string> = {
    Windows: 'windows', macOS: 'macos', Linux: 'linux', Android: 'android',
    iOS: 'ios', 'Chrome OS': 'chromeos', Ubuntu: 'ubuntu',
  }
  return map[name || ''] || 'unknown'
}

function stabClass(v?: number) {
  if (!v) return ''
  if (v >= 70) return 'good'
  if (v >= 40) return 'mid'
  return 'low'
}
</script>

<template>
  <div class="shared-result">
    <div class="header">
      <h2>Результаты SpeedTest</h2>
      <p class="meta">Тест от {{ testedAt }}</p>
      <p v-if="expiresAt" class="expires">
        Ссылка действительна до {{ new Date(expiresAt).toLocaleString('ru') }}
      </p>
    </div>

    <div class="highlights">
      <div class="highlight download">
        <span class="label">Download</span>
        <span class="value">{{ formatSpeed(result.download_mbps) }}</span>
        <span class="unit">Mbps</span>
      </div>
      <div class="highlight upload">
        <span class="label">Upload</span>
        <span class="value">{{ formatSpeed(result.upload_mbps) }}</span>
        <span class="unit">Mbps</span>
      </div>
      <div class="highlight ping">
        <span class="label">Ping</span>
        <span class="value">{{ formatMs(result.ping_ms) }}</span>
        <span class="unit">ms</span>
      </div>
    </div>

    <div class="details-grid">
      <div class="detail-card">
        <h3>Download</h3>
        <div class="rows">
          <div class="row"><span>Итог</span><strong>{{ formatSpeed(result.download_mbps) }} Mbps</strong></div>
          <div class="row"><span>Средняя</span><strong>{{ formatSpeed(result.download_avg_mbps) }} Mbps</strong></div>
          <div class="row"><span>Мин / Макс</span><strong>{{ formatSpeed(result.download_min_mbps) }} / {{ formatSpeed(result.download_max_mbps) }}</strong></div>
          <div class="row"><span>Медиана</span><strong>{{ formatSpeed(result.download_median_mbps) }} Mbps</strong></div>
          <div class="row">
            <span>Стабильность</span>
            <strong :class="stabClass(result.download_stability)">{{ result.download_stability ?? '—' }}%</strong>
          </div>
        </div>
      </div>

      <div class="detail-card">
        <h3>Upload</h3>
        <div class="rows">
          <div class="row"><span>Итог</span><strong>{{ formatSpeed(result.upload_mbps) }} Mbps</strong></div>
          <div class="row"><span>Средняя</span><strong>{{ formatSpeed(result.upload_avg_mbps) }} Mbps</strong></div>
          <div class="row"><span>Мин / Макс</span><strong>{{ formatSpeed(result.upload_min_mbps) }} / {{ formatSpeed(result.upload_max_mbps) }}</strong></div>
          <div class="row"><span>Медиана</span><strong>{{ formatSpeed(result.upload_median_mbps) }} Mbps</strong></div>
          <div class="row">
            <span>Стабильность</span>
            <strong :class="stabClass(result.upload_stability)">{{ result.upload_stability ?? '—' }}%</strong>
          </div>
        </div>
      </div>

      <div class="detail-card">
        <h3>Ping &amp; качество</h3>
        <div class="rows">
          <div class="row"><span>Ping</span><strong>{{ formatMs(result.ping_ms) }} ms</strong></div>
          <div class="row"><span>Мин / Макс</span><strong>{{ formatMs(result.ping_min_ms) }} / {{ formatMs(result.ping_max_ms) }}</strong></div>
          <div class="row"><span>Медиана</span><strong>{{ formatMs(result.ping_median_ms) }} ms</strong></div>
          <div class="row"><span>Jitter</span><strong>{{ formatMs(result.jitter_ms) }} ms</strong></div>
          <div class="row"><span>Packet Loss</span><strong>{{ result.packet_loss }}%</strong></div>
        </div>
      </div>
    </div>

    <div v-if="result.browser || result.os" class="client-row">
      <div v-if="result.browser" class="client-chip">
        <BrowserIcon :browser-key="browserKey(result.browser)" :size="18" />
        {{ result.browser }}
      </div>
      <div v-if="result.os" class="client-chip">
        <OsIcon :os-key="osKey(result.os)" :size="18" />
        {{ result.os }}
      </div>
    </div>
  </div>
</template>

<style scoped>
.shared-result {
  max-width: 900px;
  margin: 0 auto;
}

.header {
  text-align: center;
  margin-bottom: 2rem;
}

.header h2 {
  font-size: 1.5rem;
  margin-bottom: 0.35rem;
}

.meta {
  color: var(--text-muted);
  font-size: 0.9rem;
}

.expires {
  margin-top: 0.75rem;
  font-size: 0.85rem;
  color: var(--accent-ping);
  padding: 0.5rem 1rem;
  background: var(--accent-ping-soft);
  border-radius: 8px;
  display: inline-block;
}

.highlights {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 1rem;
  margin-bottom: 2rem;
}

@media (max-width: 600px) {
  .highlights { grid-template-columns: 1fr; }
}

.highlight {
  text-align: center;
  padding: 1.25rem;
  border-radius: 16px;
  border: 1px solid var(--surface-glass-border);
  background: var(--surface-glass);
}

.highlight .label {
  display: block;
  font-size: 0.7rem;
  text-transform: uppercase;
  letter-spacing: 0.1em;
  color: var(--text-muted);
  margin-bottom: 0.35rem;
}

.highlight .value {
  display: block;
  font-size: 2rem;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
}

.highlight .unit {
  font-size: 0.85rem;
  color: var(--text-muted);
}

.highlight.download .value { color: var(--accent-dl); }
.highlight.upload .value { color: var(--accent-ul); }
.highlight.ping .value { color: var(--accent-ping); }

.details-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(240px, 1fr));
  gap: 1rem;
  margin-bottom: 1.5rem;
}

.detail-card {
  padding: 1rem 1.25rem;
  border-radius: 12px;
  background: var(--surface-glass);
  border: 1px solid var(--surface-glass-border);
}

.detail-card h3 {
  font-size: 0.8rem;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--text-muted);
  margin-bottom: 0.75rem;
}

.rows {
  display: flex;
  flex-direction: column;
  gap: 0.45rem;
}

.row {
  display: flex;
  justify-content: space-between;
  gap: 1rem;
  font-size: 0.85rem;
}

.row span { color: var(--text-muted); }
.row strong { font-variant-numeric: tabular-nums; }
.row strong.good { color: var(--color-good); }
.row strong.mid { color: var(--color-mid); }
.row strong.low { color: var(--color-low); }

.client-row {
  display: flex;
  justify-content: center;
  flex-wrap: wrap;
  gap: 0.75rem;
}

.client-chip {
  display: inline-flex;
  align-items: center;
  gap: 0.45rem;
  padding: 0.4rem 0.85rem;
  border-radius: 999px;
  background: var(--overlay-1);
  font-size: 0.85rem;
}
</style>
