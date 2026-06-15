<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { TestResult } from '@/types'
import { formatSpeed } from '@/utils/stats'
import BrowserIcon from '@/components/icons/BrowserIcon.vue'
import OsIcon from '@/components/icons/OsIcon.vue'
import ShareButton from '@/components/ShareButton.vue'

defineProps<{
  tests: TestResult[]
  showIp?: boolean
  showShare?: boolean
}>()

const { t, locale } = useI18n()

function fmtSpeed(v?: number) {
  if (v == null || v === 0) return '—'
  return formatSpeed(v)
}

function fmtMs(v?: number) {
  if (v == null || v === 0) return '—'
  return v.toFixed(1)
}

function fmtStab(v?: number) {
  if (v == null || v === 0) return '—'
  return `${v}%`
}

function stabClass(v?: number) {
  if (!v) return ''
  if (v >= 70) return 'good'
  if (v >= 40) return 'mid'
  return 'low'
}

function browserKey(name?: string) {
  if (!name) return 'unknown'
  const map: Record<string, string> = {
    Chrome: 'chrome', Firefox: 'firefox', Safari: 'safari', Edge: 'edge',
    Opera: 'opera', Brave: 'brave', Vivaldi: 'vivaldi', Yandex: 'yandex',
    'Samsung Internet': 'samsung', 'Internet Explorer': 'ie',
  }
  return map[name] || 'unknown'
}

function osKey(name?: string) {
  if (!name) return 'unknown'
  const map: Record<string, string> = {
    Windows: 'windows', macOS: 'macos', Linux: 'linux', Android: 'android',
    iOS: 'ios', 'Chrome OS': 'chromeos', Ubuntu: 'ubuntu', Fedora: 'fedora',
    Debian: 'debian', FreeBSD: 'freebsd',
  }
  return map[name] || 'unknown'
}
</script>

<template>
  <div class="table-wrap">
    <table class="history-table">
      <thead>
        <tr class="group-row">
          <th rowspan="2">{{ t('common.date') }}</th>
          <th v-if="showIp" rowspan="2">{{ t('common.ip') }}</th>
          <th colspan="6" class="group download">{{ t('speedtest.download') }}</th>
          <th colspan="6" class="group upload">{{ t('speedtest.upload') }}</th>
          <th colspan="4" class="group ping">{{ t('speedtest.ping') }}</th>
          <th rowspan="2">{{ t('speedtest.jitter') }}</th>
          <th rowspan="2">{{ t('speedtest.loss') }}</th>
          <th v-if="showIp" rowspan="2">{{ t('common.browser') }}</th>
          <th v-if="showIp" rowspan="2">{{ t('common.os') }}</th>
          <th v-if="showShare" rowspan="2">{{ t('common.share') }}</th>
        </tr>
        <tr class="sub-row">
          <th>{{ t('common.total') }}</th>
          <th>{{ t('common.avg') }}</th>
          <th>{{ t('common.min') }}</th>
          <th>{{ t('common.max') }}</th>
          <th>{{ t('common.median') }}</th>
          <th>{{ t('common.stability') }}</th>
          <th>{{ t('common.total') }}</th>
          <th>{{ t('common.avg') }}</th>
          <th>{{ t('common.min') }}</th>
          <th>{{ t('common.max') }}</th>
          <th>{{ t('common.median') }}</th>
          <th>{{ t('common.stability') }}</th>
          <th>{{ t('common.avg') }}</th>
          <th>{{ t('common.min') }}</th>
          <th>{{ t('common.max') }}</th>
          <th>{{ t('common.median') }}</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="row in tests" :key="row.id">
          <td class="date">{{ row.created_at ? new Date(row.created_at).toLocaleString(locale) : '—' }}</td>
          <td v-if="showIp" class="mono ip-cell">{{ row.client_ip || '—' }}</td>
          <td class="val highlight-dl">{{ fmtSpeed(row.download_mbps) }}</td>
          <td class="val">{{ fmtSpeed(row.download_avg_mbps) }}</td>
          <td class="val muted">{{ fmtSpeed(row.download_min_mbps) }}</td>
          <td class="val muted">{{ fmtSpeed(row.download_max_mbps) }}</td>
          <td class="val">{{ fmtSpeed(row.download_median_mbps) }}</td>
          <td class="val" :class="stabClass(row.download_stability)">{{ fmtStab(row.download_stability) }}</td>
          <td class="val highlight-ul">{{ fmtSpeed(row.upload_mbps) }}</td>
          <td class="val">{{ fmtSpeed(row.upload_avg_mbps) }}</td>
          <td class="val muted">{{ fmtSpeed(row.upload_min_mbps) }}</td>
          <td class="val muted">{{ fmtSpeed(row.upload_max_mbps) }}</td>
          <td class="val">{{ fmtSpeed(row.upload_median_mbps) }}</td>
          <td class="val" :class="stabClass(row.upload_stability)">{{ fmtStab(row.upload_stability) }}</td>
          <td class="val">{{ fmtMs(row.ping_ms) }}</td>
          <td class="val muted">{{ fmtMs(row.ping_min_ms) }}</td>
          <td class="val muted">{{ fmtMs(row.ping_max_ms) }}</td>
          <td class="val">{{ fmtMs(row.ping_median_ms) }}</td>
          <td class="val">{{ fmtMs(row.jitter_ms) }}</td>
          <td class="val">{{ row.packet_loss }}%</td>
          <td v-if="showIp" class="icon-cell">
            <BrowserIcon :browser-key="browserKey(row.browser)" :size="16" />
            {{ row.browser || '—' }}
          </td>
          <td v-if="showIp" class="icon-cell">
            <OsIcon :os-key="osKey(row.os)" :size="16" />
            {{ row.os || '—' }}
          </td>
          <td v-if="showShare" class="share-cell">
            <ShareButton v-if="row.id" :result-id="row.id" compact />
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<style scoped>
.table-wrap {
  overflow-x: auto;
  border-radius: 12px;
}

.history-table {
  width: 100%;
  min-width: 1100px;
  border-collapse: collapse;
  font-size: 0.8rem;
}

.history-table th,
.history-table td {
  padding: 0.55rem 0.65rem;
  border-bottom: 1px solid var(--border);
  white-space: nowrap;
}

.history-table th {
  background: var(--overlay-1);
  color: var(--text-muted);
  font-weight: 600;
  font-size: 0.68rem;
  text-transform: uppercase;
  letter-spacing: 0.06em;
}

.group-row .group {
  text-align: center;
  border-bottom: 1px solid var(--border);
}

.group.download { color: var(--accent-dl); }
.group.upload { color: var(--accent-ul); }
.group.ping { color: var(--accent-ping); }

.sub-row th {
  font-size: 0.62rem;
  padding: 0.4rem 0.5rem;
}

.history-table tbody tr:hover {
  background: var(--overlay-1);
}

.date {
  color: var(--text-muted);
  font-size: 0.75rem;
}

.mono {
  font-family: ui-monospace, monospace;
  font-size: 0.75rem;
}

.icon-cell {
  display: flex;
  align-items: center;
  gap: 0.4rem;
}

.share-cell {
  min-width: 120px;
  vertical-align: middle;
}

.val {
  font-variant-numeric: tabular-nums;
  text-align: right;
}

.highlight-dl { color: var(--accent-dl); font-weight: 600; }
.highlight-ul { color: var(--accent-ul); font-weight: 600; }
.muted { color: var(--text-muted); }

.val.good { color: var(--color-good); font-weight: 600; }
.val.mid { color: var(--color-mid); font-weight: 600; }
.val.low { color: var(--color-low); font-weight: 600; }
</style>
