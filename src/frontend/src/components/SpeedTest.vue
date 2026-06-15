<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { api } from '@/api/client'
import SpeedGauge from '@/components/SpeedGauge.vue'
import TestStatsPanel from '@/components/TestStatsPanel.vue'
import ClientInfoPanel from '@/components/ClientInfoPanel.vue'
import ShareButton from '@/components/ShareButton.vue'
import type { ClientInfo, TestResult } from '@/types'
import { computeStats, stabilityPercent, type MetricStats, type TestStats } from '@/utils/stats'

type Phase = 'idle' | 'ping' | 'download' | 'upload' | 'done'

const { t } = useI18n()
const phase = ref<Phase>('idle')
const liveDownload = ref(0)
const liveUpload = ref(0)
const livePing = ref(0)
const results = ref<TestResult>({
  download_mbps: 0,
  upload_mbps: 0,
  ping_ms: 0,
  jitter_ms: 0,
  packet_loss: 0,
})
const clientInfo = ref<ClientInfo | null>(null)
const clientInfoLoading = ref(true)
const error = ref('')
const progress = ref(0)
const testStats = ref<TestStats | null>(null)
const savedResultId = ref<string | null>(null)

const isRunning = computed(() => !['idle', 'done'].includes(phase.value))

const phaseSteps = computed(() => [
  { key: 'ping', label: t('speedtest.ping') },
  { key: 'download', label: t('speedtest.download') },
  { key: 'upload', label: t('speedtest.upload') },
] as const)

const phaseIndex = computed(() => {
  if (phase.value === 'ping') return 0
  if (phase.value === 'download') return 1
  if (phase.value === 'upload') return 2
  if (phase.value === 'done') return 3
  return -1
})

const statusText = computed(() => {
  const map: Record<Phase, string> = {
    idle: t('speedtest.statusIdle'),
    ping: t('speedtest.statusPing'),
    download: t('speedtest.statusDownload'),
    upload: t('speedtest.statusUpload'),
    done: t('speedtest.statusDone'),
  }
  return map[phase.value]
})

onMounted(async () => {
  try {
    clientInfo.value = await api.getClientInfo()
  } catch {
    // optional
  } finally {
    clientInfoLoading.value = false
  }
})

function smooth(current: number, next: number, factor = 0.35) {
  return current + (next - current) * factor
}

async function measurePingLive(onUpdate: (ms: number) => void): Promise<{ stats: MetricStats; jitter: number }> {
  const samples: number[] = []
  for (let i = 0; i < 12; i++) {
    const start = performance.now()
    const res = await fetch(`/api/v1/speedtest/ping?t=${Date.now()}`)
    await res.json()
    const sample = performance.now() - start
    samples.push(sample)
    const avg = samples.reduce((a, b) => a + b, 0) / samples.length
    onUpdate(avg)
    progress.value = 8 + (i / 12) * 17
  }
  const avg = samples.reduce((a, b) => a + b, 0) / samples.length
  const jitter = samples.reduce((sum, s) => sum + Math.abs(s - avg), 0) / samples.length
  return { stats: computeStats(samples, avg), jitter }
}

async function measureDownloadLive(onUpdate: (mbps: number) => void): Promise<MetricStats> {
  const durationMs = 10000
  const chunkSize = 512 * 1024
  const samples: number[] = []
  let totalBytes = 0
  let smoothed = 0
  const start = performance.now()

  while (performance.now() - start < durationMs) {
    const chunkStart = performance.now()
    const res = await fetch(`/api/v1/speedtest/download?size=${chunkSize}&t=${Date.now()}`)
    const buf = await res.arrayBuffer()
    totalBytes += buf.byteLength
    const now = performance.now()
    const chunkSec = (now - chunkStart) / 1000
    const chunkMbps = (buf.byteLength * 8) / (chunkSec * 1_000_000)
    samples.push(chunkMbps)
    const overallSec = (now - start) / 1000
    const overallMbps = (totalBytes * 8) / (overallSec * 1_000_000)
    smoothed = smooth(smoothed, chunkMbps * 0.65 + overallMbps * 0.35)
    onUpdate(smoothed)
    progress.value = 25 + Math.min((now - start) / durationMs, 1) * 35
  }

  const elapsed = (performance.now() - start) / 1000
  const overall = (totalBytes * 8) / (elapsed * 1_000_000)
  return computeStats(samples, overall)
}

async function measureUploadLive(onUpdate: (mbps: number) => void): Promise<MetricStats> {
  const durationMs = 10000
  const chunkSize = 256 * 1024
  const samples: number[] = []
  let totalBytes = 0
  let smoothed = 0
  const start = performance.now()

  while (performance.now() - start < durationMs) {
    const chunkStart = performance.now()
    const data = new Uint8Array(chunkSize)
    await fetch('/api/v1/speedtest/upload', { method: 'POST', body: data })
    totalBytes += chunkSize
    const now = performance.now()
    const chunkSec = (now - chunkStart) / 1000
    const chunkMbps = (chunkSize * 8) / (chunkSec * 1_000_000)
    samples.push(chunkMbps)
    const overallSec = (now - start) / 1000
    const overallMbps = (totalBytes * 8) / (overallSec * 1_000_000)
    smoothed = smooth(smoothed, chunkMbps * 0.65 + overallMbps * 0.35)
    onUpdate(smoothed)
    progress.value = 60 + Math.min((now - start) / durationMs, 1) * 35
  }

  const elapsed = (performance.now() - start) / 1000
  const overall = (totalBytes * 8) / (elapsed * 1_000_000)
  return computeStats(samples, overall)
}

function resetLive() {
  liveDownload.value = 0
  liveUpload.value = 0
  livePing.value = 0
  progress.value = 0
  testStats.value = null
}

function round2(n: number) {
  return Math.round(n * 100) / 100
}

async function runTest() {
  error.value = ''
  resetLive()
  results.value = { download_mbps: 0, upload_mbps: 0, ping_ms: 0, jitter_ms: 0, packet_loss: 0 }
  savedResultId.value = null

  try {
    phase.value = 'ping'
    const pingResult = await measurePingLive((ms) => { livePing.value = ms })
    results.value.ping_ms = Math.round(pingResult.stats.avg * 100) / 100
    results.value.jitter_ms = Math.round(pingResult.jitter * 100) / 100
    results.value.packet_loss = 0
    livePing.value = results.value.ping_ms

    phase.value = 'download'
    liveDownload.value = 0
    const downloadStats = await measureDownloadLive((mbps) => { liveDownload.value = mbps })
    results.value.download_mbps = Math.round(downloadStats.overall * 100) / 100
    liveDownload.value = results.value.download_mbps

    phase.value = 'upload'
    liveUpload.value = 0
    const uploadStats = await measureUploadLive((mbps) => { liveUpload.value = mbps })
    results.value.upload_mbps = Math.round(uploadStats.overall * 100) / 100
    liveUpload.value = results.value.upload_mbps

    testStats.value = {
      download: downloadStats,
      upload: uploadStats,
      ping: pingResult.stats,
    }

    phase.value = 'done'
    progress.value = 100

    const saved = await api.saveResult({
      ...results.value,
      download_avg_mbps: round2(downloadStats.avg),
      download_min_mbps: round2(downloadStats.min),
      download_max_mbps: round2(downloadStats.max),
      download_median_mbps: round2(downloadStats.median),
      download_stability: stabilityPercent(downloadStats),
      upload_avg_mbps: round2(uploadStats.avg),
      upload_min_mbps: round2(uploadStats.min),
      upload_max_mbps: round2(uploadStats.max),
      upload_median_mbps: round2(uploadStats.median),
      upload_stability: stabilityPercent(uploadStats),
      ping_min_ms: round2(pingResult.stats.min),
      ping_max_ms: round2(pingResult.stats.max),
      ping_median_ms: round2(pingResult.stats.median),
      user_agent: navigator.userAgent,
      browser: clientInfo.value?.browser,
      os: clientInfo.value?.os,
    })
    savedResultId.value = saved.id ?? null
  } catch {
    error.value = t('speedtest.testError')
    phase.value = 'idle'
    resetLive()
  }
}

const downloadDisplay = computed(() => {
  if (phase.value === 'download') return liveDownload.value
  if (phase.value === 'done' && testStats.value) return testStats.value.download.overall
  return results.value.download_mbps
})
const uploadDisplay = computed(() => {
  if (phase.value === 'upload') return liveUpload.value
  if (phase.value === 'done' && testStats.value) return testStats.value.upload.overall
  return results.value.upload_mbps
})
</script>

<template>
  <div class="speedtest" :class="{ running: isRunning }">
    <ClientInfoPanel
      v-if="clientInfo || clientInfoLoading"
      :info="clientInfo || { ip: '—', user_agent: '', browser: '—', browser_key: 'unknown', os: '—', os_key: 'unknown' }"
      :loading="clientInfoLoading"
      class="client-info-top"
    />

    <div class="stage">
      <div class="stage-bg" />
      <div class="stage-grid" />

      <div class="phase-bar">
        <div class="phase-track">
          <div class="phase-fill" :style="{ width: progress + '%' }" />
        </div>
        <div class="phase-steps">
          <div
            v-for="(step, i) in phaseSteps"
            :key="step.key"
            class="phase-step"
            :class="{
              done: phaseIndex > i || phase === 'done',
              active: phase === step.key,
            }"
          >
            <span class="step-dot" />
            {{ step.label }}
          </div>
        </div>
      </div>

      <p class="status-text">{{ statusText }}</p>

      <div class="gauges-row">
        <SpeedGauge
          variant="download"
          label="Download"
          unit="Mbps"
          :value="downloadDisplay"
          :active="phase === 'download'"
          :idle="phase !== 'download' && phase !== 'done'"
        />
        <SpeedGauge
          variant="upload"
          label="Upload"
          unit="Mbps"
          :value="uploadDisplay"
          :active="phase === 'upload'"
          :idle="phase !== 'upload' && phase !== 'done'"
        />
      </div>

      <div class="metrics-row">
        <div class="metric-pill" :class="{ active: phase === 'ping' }">
          <span class="metric-icon">◎</span>
          <div>
            <span class="metric-label">{{ t('speedtest.ping') }}</span>
            <span class="metric-value">{{ (phase === 'ping' ? livePing : results.ping_ms).toFixed(1) }} ms</span>
          </div>
        </div>
        <div class="metric-pill" :class="{ lit: results.jitter_ms > 0 }">
          <span class="metric-icon">〜</span>
          <div>
            <span class="metric-label">{{ t('speedtest.jitter') }}</span>
            <span class="metric-value">{{ results.jitter_ms.toFixed(1) }} ms</span>
          </div>
        </div>
        <div class="metric-pill" :class="{ lit: phase === 'done' }">
          <span class="metric-icon">◌</span>
          <div>
            <span class="metric-label">{{ t('speedtest.loss') }}</span>
            <span class="metric-value">{{ results.packet_loss }}%</span>
          </div>
        </div>
      </div>

      <button
        class="start-btn"
        :disabled="isRunning"
        @click="runTest"
      >
        <span v-if="!isRunning" class="btn-glow" />
        <span class="btn-label">
          {{ phase === 'done' ? t('speedtest.retry') : isRunning ? t('speedtest.running') : t('speedtest.start') }}
        </span>
      </button>

      <p v-if="error" class="error-msg">{{ error }}</p>

      <TestStatsPanel v-if="phase === 'done' && testStats" :stats="testStats" />
      <ShareButton v-if="phase === 'done' && savedResultId" :result-id="savedResultId" />
    </div>
  </div>
</template>

<style scoped>
.speedtest {
  max-width: 920px;
  margin: 0 auto;
  padding: 0 1rem 2rem;
}

.client-info-top {
  margin-bottom: 1.25rem;
}

.stage {
  position: relative;
  padding: 2rem 1.5rem 2.5rem;
  border-radius: 24px;
  border: 1px solid var(--surface-stage-border);
  background: var(--surface-stage-bg);
  overflow: hidden;
  box-shadow: var(--surface-stage-shadow);
  transition: background 0.35s ease, border-color 0.35s ease, box-shadow 0.35s ease;
}

.stage-bg {
  position: absolute;
  inset: 0;
  background: var(--surface-stage-glow);
  pointer-events: none;
}

.running .stage-bg {
  animation: bg-shift 4s ease-in-out infinite alternate;
}

@keyframes bg-shift {
  from { opacity: 0.8; }
  to { opacity: 1; }
}

.stage-grid {
  position: absolute;
  inset: 0;
  background-image:
    linear-gradient(var(--surface-grid) 1px, transparent 1px),
    linear-gradient(90deg, var(--surface-grid) 1px, transparent 1px);
  background-size: 40px 40px;
  mask-image: radial-gradient(ellipse 80% 70% at 50% 40%, black, transparent);
  pointer-events: none;
}

.phase-bar {
  position: relative;
  margin-bottom: 1.25rem;
}

.phase-track {
  height: 3px;
  background: var(--overlay-2);
  border-radius: 99px;
  overflow: hidden;
  margin-bottom: 0.75rem;
}

.phase-fill {
  height: 100%;
  background: linear-gradient(90deg, var(--accent-dl), var(--accent-dl-2), var(--accent-ul));
  border-radius: 99px;
  transition: width 0.25s ease-out;
  box-shadow: 0 0 12px var(--accent-dl-glow);
}

.phase-steps {
  display: flex;
  justify-content: space-between;
  gap: 0.5rem;
}

.phase-step {
  display: flex;
  align-items: center;
  gap: 0.4rem;
  font-size: 0.7rem;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.1em;
  color: var(--text-faint);
  transition: color 0.3s;
}

.phase-step.active {
  color: var(--accent-cyan);
}

.phase-step.done {
  color: var(--text-tertiary);
}

.step-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: currentColor;
  opacity: 0.5;
}

.phase-step.active .step-dot {
  opacity: 1;
  box-shadow: 0 0 10px currentColor;
  animation: dot-pulse 1s ease-in-out infinite;
}

@keyframes dot-pulse {
  0%, 100% { transform: scale(1); }
  50% { transform: scale(1.25); }
}

.status-text {
  position: relative;
  text-align: center;
  font-size: 0.95rem;
  color: var(--text-secondary);
  margin-bottom: 1.5rem;
  min-height: 1.4em;
}

.gauges-row {
  position: relative;
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 1rem 2rem;
  margin-bottom: 1.75rem;
}

@media (max-width: 600px) {
  .gauges-row {
    grid-template-columns: 1fr;
    gap: 0.5rem;
  }
}

.metrics-row {
  display: flex;
  justify-content: center;
  flex-wrap: wrap;
  gap: 0.75rem;
  margin-bottom: 2rem;
}

.metric-pill {
  display: flex;
  align-items: center;
  gap: 0.65rem;
  padding: 0.65rem 1.1rem;
  border-radius: 999px;
  background: var(--overlay-1);
  border: 1px solid var(--overlay-border);
  transition: all 0.3s;
}

.metric-pill.active,
.metric-pill.lit {
  border-color: var(--accent-ping-border);
  background: var(--accent-ping-soft);
  box-shadow: 0 0 20px var(--accent-ping-glow);
}

.metric-icon {
  font-size: 1rem;
  opacity: 0.6;
}

.metric-label {
  display: block;
  font-size: 0.65rem;
  text-transform: uppercase;
  letter-spacing: 0.1em;
  color: var(--text-tertiary);
}

.metric-value {
  display: block;
  font-size: 1rem;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
  color: var(--text);
}

.start-btn {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  max-width: 320px;
  margin: 0 auto;
  padding: 1rem 2rem;
  border: none;
  border-radius: 14px;
  font-size: 1rem;
  font-weight: 600;
  color: #fff;
  cursor: pointer;
  background: linear-gradient(135deg, #3b82f6 0%, #2563eb 50%, #1d4ed8 100%);
  box-shadow: 0 8px 32px rgba(59, 130, 246, 0.35);
  transition: transform 0.2s, box-shadow 0.2s, opacity 0.2s;
  overflow: hidden;
}

.start-btn:hover:not(:disabled) {
  transform: translateY(-2px);
  box-shadow: 0 12px 40px rgba(59, 130, 246, 0.45);
}

.start-btn:disabled {
  opacity: 0.65;
  cursor: not-allowed;
  transform: none;
}

.btn-glow {
  position: absolute;
  inset: 0;
  background: linear-gradient(105deg, transparent 40%, rgba(255, 255, 255, 0.15) 50%, transparent 60%);
  animation: shimmer 3s ease-in-out infinite;
}

@keyframes shimmer {
  0% { transform: translateX(-100%); }
  100% { transform: translateX(100%); }
}

.btn-label {
  position: relative;
  z-index: 1;
}

.error-msg {
  text-align: center;
  color: var(--color-low);
  margin-top: 1rem;
  font-size: 0.9rem;
}

</style>
