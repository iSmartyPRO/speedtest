export interface MetricStats {
  avg: number
  min: number
  max: number
  median: number
  stddev: number
  samples: number
  /** Общая пропускная способность: всего данных / всё время */
  overall: number
}

export interface TestStats {
  download: MetricStats
  upload: MetricStats
  ping: MetricStats
}

export function computeStats(samples: number[], overall: number): MetricStats {
  if (samples.length === 0) {
    return { avg: 0, min: 0, max: 0, median: 0, stddev: 0, samples: 0, overall }
  }
  const sorted = [...samples].sort((a, b) => a - b)
  const avg = samples.reduce((a, b) => a + b, 0) / samples.length
  const mid = Math.floor(sorted.length / 2)
  const median = sorted.length % 2 === 0
    ? (sorted[mid - 1] + sorted[mid]) / 2
    : sorted[mid]
  const variance = samples.reduce((sum, v) => sum + (v - avg) ** 2, 0) / samples.length
  return {
    avg,
    min: sorted[0],
    max: sorted[sorted.length - 1],
    median,
    stddev: Math.sqrt(variance),
    samples: samples.length,
    overall,
  }
}

export function stabilityPercent(stats: MetricStats): number {
  if (stats.avg <= 0) return 100
  const cv = stats.stddev / stats.avg
  return Math.max(0, Math.min(100, Math.round((1 - cv) * 100)))
}

export function formatSpeed(mbps: number): string {
  if (mbps >= 100) return mbps.toFixed(0)
  if (mbps >= 10) return mbps.toFixed(1)
  return mbps.toFixed(2)
}

export function formatMs(ms: number): string {
  return ms.toFixed(1)
}
