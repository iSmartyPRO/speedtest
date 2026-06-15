<script setup lang="ts">
import { computed } from 'vue'
import type { TestStats } from '@/utils/stats'
import { formatMs, formatSpeed, stabilityPercent } from '@/utils/stats'

const props = defineProps<{ stats: TestStats }>()

const downloadStability = computed(() => stabilityPercent(props.stats.download))
const uploadStability = computed(() => stabilityPercent(props.stats.upload))

function rangeStyle(stats: { min: number; max: number; avg: number }) {
  const span = stats.max - stats.min || 1
  const left = ((stats.avg - stats.min) / span) * 100
  return { left: `${Math.max(4, Math.min(96, left))}%` }
}
</script>

<template>
  <div class="stats-panel">
    <div class="stats-header">
      <h3>Итоговая статистика</h3>
      <p>Реальные показатели на основе {{ stats.download.samples + stats.upload.samples }} измерений за тест</p>
    </div>

    <div class="stats-grid">
      <!-- Download -->
      <div class="stats-card download">
        <div class="card-head">
          <span class="card-icon">↓</span>
          <div>
            <span class="card-title">Download</span>
            <span class="card-hint">скорость загрузки</span>
          </div>
          <div class="overall-badge">
            <span class="overall-value">{{ formatSpeed(stats.download.overall) }}</span>
            <span class="overall-unit">Mbps</span>
          </div>
        </div>

        <div class="range-viz">
          <div class="range-track">
            <div class="range-fill" />
            <div class="range-marker" :style="rangeStyle(stats.download)" />
          </div>
          <div class="range-labels">
            <span>{{ formatSpeed(stats.download.min) }}</span>
            <span>средн. {{ formatSpeed(stats.download.avg) }}</span>
            <span>{{ formatSpeed(stats.download.max) }}</span>
          </div>
        </div>

        <div class="stats-rows">
          <div class="stat-row highlight">
            <span>Итоговая скорость</span>
            <strong>{{ formatSpeed(stats.download.overall) }} Mbps</strong>
          </div>
          <div class="stat-row">
            <span>Средняя по отрезкам</span>
            <strong>{{ formatSpeed(stats.download.avg) }} Mbps</strong>
          </div>
          <div class="stat-row">
            <span>Медиана</span>
            <strong>{{ formatSpeed(stats.download.median) }} Mbps</strong>
          </div>
          <div class="stat-row">
            <span>Мин / Макс</span>
            <strong>{{ formatSpeed(stats.download.min) }} / {{ formatSpeed(stats.download.max) }} Mbps</strong>
          </div>
          <div class="stat-row">
            <span>Стабильность</span>
            <strong :class="downloadStability >= 70 ? 'good' : downloadStability >= 40 ? 'mid' : 'low'">
              {{ downloadStability }}%
            </strong>
          </div>
        </div>
      </div>

      <!-- Upload -->
      <div class="stats-card upload">
        <div class="card-head">
          <span class="card-icon">↑</span>
          <div>
            <span class="card-title">Upload</span>
            <span class="card-hint">скорость отдачи</span>
          </div>
          <div class="overall-badge">
            <span class="overall-value">{{ formatSpeed(stats.upload.overall) }}</span>
            <span class="overall-unit">Mbps</span>
          </div>
        </div>

        <div class="range-viz">
          <div class="range-track">
            <div class="range-fill upload-fill" />
            <div class="range-marker upload-marker" :style="rangeStyle(stats.upload)" />
          </div>
          <div class="range-labels">
            <span>{{ formatSpeed(stats.upload.min) }}</span>
            <span>средн. {{ formatSpeed(stats.upload.avg) }}</span>
            <span>{{ formatSpeed(stats.upload.max) }}</span>
          </div>
        </div>

        <div class="stats-rows">
          <div class="stat-row highlight">
            <span>Итоговая скорость</span>
            <strong>{{ formatSpeed(stats.upload.overall) }} Mbps</strong>
          </div>
          <div class="stat-row">
            <span>Средняя по отрезкам</span>
            <strong>{{ formatSpeed(stats.upload.avg) }} Mbps</strong>
          </div>
          <div class="stat-row">
            <span>Медиана</span>
            <strong>{{ formatSpeed(stats.upload.median) }} Mbps</strong>
          </div>
          <div class="stat-row">
            <span>Мин / Макс</span>
            <strong>{{ formatSpeed(stats.upload.min) }} / {{ formatSpeed(stats.upload.max) }} Mbps</strong>
          </div>
          <div class="stat-row">
            <span>Стабильность</span>
            <strong :class="uploadStability >= 70 ? 'good' : uploadStability >= 40 ? 'mid' : 'low'">
              {{ uploadStability }}%
            </strong>
          </div>
        </div>
      </div>
    </div>

  <!-- Ping -->
    <div class="ping-card">
      <div class="ping-head">
        <span class="card-icon ping-icon">◎</span>
        <span class="card-title">Задержка (Ping)</span>
        <span class="ping-samples">{{ stats.ping.samples }} замеров</span>
      </div>
      <div class="ping-metrics">
        <div class="ping-metric main">
          <span class="pm-label">Средняя</span>
          <span class="pm-value">{{ formatMs(stats.ping.avg) }} <small>ms</small></span>
        </div>
        <div class="ping-metric">
          <span class="pm-label">Медиана</span>
          <span class="pm-value">{{ formatMs(stats.ping.median) }} <small>ms</small></span>
        </div>
        <div class="ping-metric">
          <span class="pm-label">Мин</span>
          <span class="pm-value">{{ formatMs(stats.ping.min) }} <small>ms</small></span>
        </div>
        <div class="ping-metric">
          <span class="pm-label">Макс</span>
          <span class="pm-value">{{ formatMs(stats.ping.max) }} <small>ms</small></span>
        </div>
      </div>
      <p class="ping-note">
        Итоговая скорость — объём переданных данных за всё время теста.
        Средняя по отрезкам отражает типичную скорость на коротких интервалах.
      </p>
    </div>
  </div>
</template>

<style scoped>
.stats-panel {
  margin-top: 1.75rem;
  padding-top: 1.75rem;
  border-top: 1px solid var(--overlay-border-strong);
  animation: fade-up 0.5s ease-out;
}

@keyframes fade-up {
  from { opacity: 0; transform: translateY(12px); }
  to { opacity: 1; transform: translateY(0); }
}

.stats-header {
  text-align: center;
  margin-bottom: 1.5rem;
}

.stats-header h3 {
  font-size: 1.1rem;
  font-weight: 700;
  margin-bottom: 0.35rem;
}

.stats-header p {
  font-size: 0.8rem;
  color: var(--text-tertiary);
}

.stats-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 1rem;
  margin-bottom: 1rem;
}

@media (max-width: 640px) {
  .stats-grid { grid-template-columns: 1fr; }
}

.stats-card {
  padding: 1.25rem;
  border-radius: 16px;
  background: var(--overlay-1);
  border: 1px solid var(--overlay-border);
}

.stats-card.download { border-color: var(--accent-dl-border); }
.stats-card.upload { border-color: var(--accent-ul-border); }

.card-head {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  margin-bottom: 1rem;
}

.card-icon {
  width: 36px;
  height: 36px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 10px;
  font-size: 1.1rem;
  font-weight: 700;
  background: var(--accent-dl-soft);
  color: var(--accent-dl);
}

.upload .card-icon {
  background: var(--accent-ul-soft);
  color: var(--accent-ul);
}

.card-title {
  display: block;
  font-weight: 700;
  font-size: 0.95rem;
}

.card-hint {
  display: block;
  font-size: 0.7rem;
  color: var(--text-muted);
}

.overall-badge {
  margin-left: auto;
  text-align: right;
}

.overall-value {
  display: block;
  font-size: 1.5rem;
  font-weight: 800;
  font-variant-numeric: tabular-nums;
  line-height: 1;
}

.download .overall-value { color: var(--accent-dl); }
.upload .overall-value { color: var(--accent-ul); }

.overall-unit {
  font-size: 0.65rem;
  text-transform: uppercase;
  letter-spacing: 0.1em;
  color: var(--text-muted);
}

.range-viz {
  margin-bottom: 1rem;
}

.range-track {
  position: relative;
  height: 6px;
  background: var(--overlay-2);
  border-radius: 99px;
  margin-bottom: 0.4rem;
}

.range-fill {
  position: absolute;
  inset: 0;
  border-radius: 99px;
  background: linear-gradient(90deg, color-mix(in srgb, var(--accent-dl) 30%, transparent), color-mix(in srgb, var(--accent-dl-2) 50%, transparent));
}

.upload-fill {
  background: linear-gradient(90deg, color-mix(in srgb, var(--accent-ul) 30%, transparent), color-mix(in srgb, var(--accent-ul-2) 50%, transparent));
}

.range-marker {
  position: absolute;
  top: 50%;
  width: 12px;
  height: 12px;
  border-radius: 50%;
  background: var(--accent-dl);
  border: 2px solid var(--gauge-marker-border);
  transform: translate(-50%, -50%);
  box-shadow: 0 0 10px var(--accent-dl-glow);
}

.upload-marker {
  background: var(--accent-ul);
  box-shadow: 0 0 10px var(--accent-ul-glow);
}

.range-labels {
  display: flex;
  justify-content: space-between;
  font-size: 0.65rem;
  color: var(--text-muted);
  font-variant-numeric: tabular-nums;
}

.stats-rows {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.stat-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 0.8rem;
  color: var(--text-secondary);
  padding: 0.35rem 0;
  border-bottom: 1px solid var(--overlay-3);
}

.stat-row:last-child { border-bottom: none; }

.stat-row.highlight {
  background: var(--overlay-1);
  margin: 0 -0.5rem;
  padding: 0.5rem;
  border-radius: 8px;
  border-bottom: none;
}

.stat-row strong {
  font-variant-numeric: tabular-nums;
  color: var(--text);
}

.stat-row strong.good { color: var(--color-good); }
.stat-row strong.mid { color: var(--color-mid); }
.stat-row strong.low { color: var(--color-low); }

.ping-card {
  padding: 1.25rem;
  border-radius: 16px;
  background: var(--overlay-1);
  border: 1px solid var(--accent-ping-border);
}

.ping-head {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  margin-bottom: 1rem;
}

.ping-icon {
  width: 32px;
  height: 32px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 8px;
  background: var(--accent-ping-soft);
  color: var(--accent-ping);
  font-size: 0.9rem;
}

.ping-samples {
  margin-left: auto;
  font-size: 0.7rem;
  color: var(--text-muted);
}

.ping-metrics {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 0.75rem;
  margin-bottom: 1rem;
}

@media (max-width: 500px) {
  .ping-metrics { grid-template-columns: repeat(2, 1fr); }
}

.ping-metric {
  text-align: center;
  padding: 0.75rem 0.5rem;
  border-radius: 10px;
  background: var(--overlay-1);
}

.ping-metric.main {
  background: var(--accent-ping-soft);
  border: 1px solid var(--accent-ping-border);
}

.pm-label {
  display: block;
  font-size: 0.65rem;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--text-tertiary);
  margin-bottom: 0.25rem;
}

.pm-value {
  font-size: 1.15rem;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
}

.pm-value small {
  font-size: 0.7rem;
  font-weight: 500;
  color: var(--text-tertiary);
}

.ping-note {
  font-size: 0.75rem;
  color: var(--text-muted);
  line-height: 1.5;
  text-align: center;
}
</style>
