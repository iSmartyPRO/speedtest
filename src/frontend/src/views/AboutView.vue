<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterLink } from 'vue-router'

const { t, tm } = useI18n()

const featureItems = computed(() => tm('about.features.items') as string[])
const howSteps = computed(() => tm('about.howItWorks.steps') as string[])

type MetricRow = { key: string; group: string }

const metrics: MetricRow[] = [
  { key: 'downloadOverall', group: 'speed' },
  { key: 'downloadAvg', group: 'speed' },
  { key: 'downloadMedian', group: 'speed' },
  { key: 'downloadMinMax', group: 'speed' },
  { key: 'downloadStability', group: 'speed' },
  { key: 'uploadOverall', group: 'speed' },
  { key: 'uploadAvg', group: 'speed' },
  { key: 'uploadMedian', group: 'speed' },
  { key: 'uploadMinMax', group: 'speed' },
  { key: 'uploadStability', group: 'speed' },
  { key: 'ping', group: 'latency' },
  { key: 'pingMedian', group: 'latency' },
  { key: 'pingMinMax', group: 'latency' },
  { key: 'jitter', group: 'latency' },
  { key: 'packetLoss', group: 'latency' },
  { key: 'ip', group: 'connection' },
  { key: 'browser', group: 'connection' },
  { key: 'os', group: 'connection' },
  { key: 'isp', group: 'connection' },
  { key: 'location', group: 'connection' },
  { key: 'network', group: 'connection' },
]

const metricGroups = ['speed', 'latency', 'connection'] as const

function metricsInGroup(group: string) {
  return metrics.filter((m) => m.group === group)
}
</script>

<template>
  <div class="about">
    <header class="hero">
      <div class="hero-badge">{{ t('about.badge') }}</div>
      <h1 class="page-title">{{ t('about.title') }}</h1>
      <p class="page-subtitle">{{ t('about.subtitle') }}</p>
    </header>

    <section class="card intro">
      <p>{{ t('about.intro.p1') }}</p>
      <p>{{ t('about.intro.p2') }}</p>
      <p class="guest-note">{{ t('about.intro.guest') }}</p>
    </section>

    <section class="card">
      <h2>{{ t('about.features.title') }}</h2>
      <ul class="feature-list">
        <li v-for="(item, i) in featureItems" :key="i">{{ item }}</li>
      </ul>
    </section>

    <section class="card">
      <h2>{{ t('about.howItWorks.title') }}</h2>
      <ol class="steps-list">
        <li v-for="(step, i) in howSteps" :key="i">{{ step }}</li>
      </ol>
    </section>

    <section class="card metrics">
      <h2>{{ t('about.metrics.title') }}</h2>
      <p class="section-lead">{{ t('about.metrics.subtitle') }}</p>

      <div v-for="group in metricGroups" :key="group" class="metric-group">
        <h3>{{ t(`about.metrics.groups.${group}`) }}</h3>
        <div class="table-wrap">
          <table>
            <thead>
              <tr>
                <th>{{ t('about.metrics.colParameter') }}</th>
                <th>{{ t('about.metrics.colUnit') }}</th>
                <th>{{ t('about.metrics.colDescription') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="row in metricsInGroup(group)" :key="row.key">
                <td class="param-name">{{ t(`about.metrics.items.${row.key}.name`) }}</td>
                <td class="param-unit">{{ t(`about.metrics.items.${row.key}.unit`) }}</td>
                <td>{{ t(`about.metrics.items.${row.key}.desc`) }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </section>

    <section class="card developer">
      <p>{{ t('about.developer.text') }}</p>
    </section>

    <div class="cta-wrap">
      <RouterLink to="/" class="btn btn-primary cta-btn">{{ t('about.cta') }}</RouterLink>
    </div>
  </div>
</template>

<style scoped>
.about {
  max-width: 820px;
  margin: 0 auto;
  padding: 0 1rem 3rem;
}

.hero {
  text-align: center;
  margin-bottom: 2rem;
}

.hero-badge {
  display: inline-block;
  padding: 0.35rem 0.9rem;
  margin-bottom: 1rem;
  font-size: 0.7rem;
  font-weight: 700;
  letter-spacing: 0.16em;
  text-transform: uppercase;
  color: var(--accent-cyan);
  background: color-mix(in srgb, var(--accent-cyan) 10%, transparent);
  border: 1px solid color-mix(in srgb, var(--accent-cyan) 25%, transparent);
  border-radius: 999px;
}

.page-title {
  font-size: clamp(1.75rem, 4vw, 2.25rem);
  font-weight: 800;
  letter-spacing: -0.03em;
  background: var(--hero-title-gradient);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
  margin-bottom: 0.5rem;
}

.page-subtitle {
  font-size: 1rem;
  color: var(--hero-subtitle);
  max-width: 560px;
  margin: 0 auto;
  line-height: 1.55;
}

.card {
  background: var(--bg-card);
  border: 1px solid var(--border);
  border-radius: var(--radius);
  padding: 1.5rem 1.75rem;
  margin-bottom: 1.25rem;
}

.card h2 {
  font-size: 1.15rem;
  font-weight: 700;
  margin-bottom: 0.75rem;
  color: var(--text);
}

.card h3 {
  font-size: 0.95rem;
  font-weight: 700;
  margin-bottom: 0.65rem;
  color: var(--accent-cyan);
  text-transform: uppercase;
  letter-spacing: 0.06em;
}

.intro p,
.developer p,
.section-lead {
  color: var(--text-secondary);
  line-height: 1.65;
  font-size: 0.95rem;
}

.intro p + p {
  margin-top: 0.85rem;
}

.guest-note {
  margin-top: 1rem;
  padding: 0.75rem 1rem;
  border-radius: 8px;
  background: color-mix(in srgb, var(--primary) 8%, transparent);
  border: 1px solid color-mix(in srgb, var(--primary) 20%, transparent);
  color: var(--text) !important;
  font-size: 0.9rem !important;
}

.feature-list,
.steps-list {
  margin: 0;
  padding-left: 1.25rem;
  color: var(--text-secondary);
  line-height: 1.65;
  font-size: 0.95rem;
}

.feature-list li + li,
.steps-list li + li {
  margin-top: 0.45rem;
}

.metric-group + .metric-group {
  margin-top: 1.5rem;
}

.table-wrap {
  overflow-x: auto;
  border-radius: 8px;
  border: 1px solid var(--border);
}

table {
  width: 100%;
  border-collapse: collapse;
  font-size: 0.875rem;
}

th,
td {
  padding: 0.65rem 0.85rem;
  text-align: left;
  vertical-align: top;
  border-bottom: 1px solid var(--border);
}

th {
  background: var(--overlay-1);
  color: var(--text-muted);
  font-weight: 600;
  font-size: 0.75rem;
  text-transform: uppercase;
  letter-spacing: 0.05em;
}

tbody tr:last-child td {
  border-bottom: none;
}

.param-name {
  font-weight: 600;
  color: var(--text);
  white-space: nowrap;
}

.param-unit {
  color: var(--accent-violet);
  font-weight: 600;
  white-space: nowrap;
  font-size: 0.8rem;
}

.developer a {
  color: var(--primary);
  text-decoration: none;
  font-weight: 600;
}

.developer a:hover {
  color: var(--primary-hover);
}

.cta-wrap {
  text-align: center;
  margin-top: 0.5rem;
}

.cta-btn {
  display: inline-flex;
  padding: 0.75rem 1.75rem;
  font-size: 1rem;
  text-decoration: none;
}
</style>
