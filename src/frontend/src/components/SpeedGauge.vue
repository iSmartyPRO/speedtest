<script setup lang="ts">
import { computed, onUnmounted, ref, watch } from 'vue'
import { storeToRefs } from 'pinia'
import { useThemeStore } from '@/stores/theme'

const props = withDefaults(defineProps<{
  value: number
  max?: number
  label: string
  unit?: string
  active?: boolean
  idle?: boolean
  variant?: 'download' | 'upload' | 'ping'
}>(), {
  max: 1000,
  unit: 'Mbps',
  active: false,
  idle: true,
  variant: 'download',
})

const SCALE_STEPS = [50, 100, 200, 500, 1000, 2000, 5000]
const ARC_RADIUS = 88
const ARC_START = -120
const ARC_SWEEP = 240
const ARC_LEN = 2 * Math.PI * ARC_RADIUS * (ARC_SWEEP / 360)

const displayValue = ref(0)
const scaleMax = ref(50)
let rafId = 0

function initialScale() {
  return props.variant === 'ping' ? 100 : 50
}

function nextScale(current: number, value: number) {
  let max = current
  for (const step of SCALE_STEPS) {
    if (step > max && value > max * 0.88) {
      max = step
    }
  }
  if (value > max * 0.88) {
    max = Math.ceil(value / 100) * 100 || max * 2
  }
  return max
}

function scaleForValue(value: number) {
  return value > 0 ? nextScale(initialScale(), value) : initialScale()
}

function animate() {
  const target = props.value
  const diff = target - displayValue.value

  if (Math.abs(diff) < 0.05) {
    displayValue.value = target
  } else {
    displayValue.value += diff * 0.18
  }

  if (props.active) {
    const needed = nextScale(scaleMax.value, Math.max(displayValue.value, target))
    if (needed > scaleMax.value) {
      scaleMax.value = needed
    }
  }

  if (props.active || Math.abs(target - displayValue.value) > 0.05) {
    rafId = requestAnimationFrame(animate)
  }
}

function startLoop() {
  cancelAnimationFrame(rafId)
  rafId = requestAnimationFrame(animate)
}

watch(() => props.value, (val) => {
  if (props.active) {
    startLoop()
  } else {
    displayValue.value = val
    if (val > 0) {
      scaleMax.value = scaleForValue(val)
    }
  }
})

watch(() => props.active, (isActive) => {
  if (isActive) {
    scaleMax.value = scaleForValue(props.value)
    startLoop()
  } else {
    cancelAnimationFrame(rafId)
    displayValue.value = props.value
    scaleMax.value = scaleForValue(props.value)
  }
}, { immediate: true })

watch(() => props.idle, (isIdle) => {
  if (isIdle && !props.active && props.value <= 0) {
    scaleMax.value = initialScale()
  }
})

onUnmounted(() => cancelAnimationFrame(rafId))

const pct = computed(() => Math.min(Math.max(displayValue.value / scaleMax.value, 0), 1))
const needleAngle = computed(() => ARC_START + pct.value * ARC_SWEEP)
const dashOffset = computed(() => ARC_LEN * (1 - pct.value))

const gradientId = computed(() => `grad-${props.variant}`)
const glowId = computed(() => `glow-${props.variant}`)

const { mode } = storeToRefs(useThemeStore())

const palette = {
  dark: {
    download: { main: '#22d3ee', secondary: '#3b82f6', glow: 'rgba(34, 211, 238, 0.45)' },
    upload: { main: '#a78bfa', secondary: '#ec4899', glow: 'rgba(167, 139, 250, 0.45)' },
    ping: { main: '#fbbf24', secondary: '#f97316', glow: 'rgba(251, 191, 36, 0.4)' },
  },
  light: {
    download: { main: '#0891b2', secondary: '#2563eb', glow: 'rgba(8, 145, 178, 0.32)' },
    upload: { main: '#7c3aed', secondary: '#db2777', glow: 'rgba(124, 58, 237, 0.28)' },
    ping: { main: '#d97706', secondary: '#ea580c', glow: 'rgba(217, 119, 6, 0.25)' },
  },
} as const

const colors = computed(() => palette[mode.value][props.variant])

const formatted = computed(() => {
  if (props.variant === 'ping') return displayValue.value.toFixed(1)
  if (displayValue.value >= 100) return displayValue.value.toFixed(0)
  if (displayValue.value >= 10) return displayValue.value.toFixed(1)
  return displayValue.value.toFixed(2)
})

function polar(cx: number, cy: number, r: number, deg: number) {
  const rad = (deg - 90) * (Math.PI / 180)
  return { x: cx + r * Math.cos(rad), y: cy + r * Math.sin(rad) }
}

function describeArc(cx: number, cy: number, r: number, startDeg: number, endDeg: number) {
  if (endDeg <= startDeg + 0.5) return ''
  const start = polar(cx, cy, r, startDeg)
  const end = polar(cx, cy, r, endDeg)
  const large = endDeg - startDeg > 180 ? 1 : 0
  return `M ${start.x} ${start.y} A ${r} ${r} 0 ${large} 1 ${end.x} ${end.y}`
}

const trackPath = computed(() => describeArc(120, 120, ARC_RADIUS, ARC_START, ARC_START + ARC_SWEEP))

const ticks = computed(() => {
  const count = 11
  return Array.from({ length: count }, (_, i) => {
    const angle = ARC_START + (i / (count - 1)) * ARC_SWEEP
    const outer = polar(120, 120, 96, angle)
    const inner = polar(120, 120, i % 2 === 0 ? 86 : 90, angle)
    const labelPos = polar(120, 120, 72, angle)
    const val = Math.round((scaleMax.value / (count - 1)) * i)
    return { outer, inner, labelPos, val, major: i % 2 === 0 }
  })
})
</script>

<template>
  <div class="gauge-wrap" :class="[variant, { active, idle: idle && !active }]">
    <div class="gauge-glow" :style="{ background: colors.glow }" />

    <svg class="gauge-svg" viewBox="0 0 240 240" aria-hidden="true">
      <defs>
        <linearGradient :id="gradientId" x1="0%" y1="0%" x2="100%" y2="100%">
          <stop offset="0%" :stop-color="colors.main" />
          <stop offset="100%" :stop-color="colors.secondary" />
        </linearGradient>
        <filter :id="glowId" x="-40%" y="-40%" width="180%" height="180%">
          <feGaussianBlur stdDeviation="3" result="blur" />
          <feMerge>
            <feMergeNode in="blur" />
            <feMergeNode in="SourceGraphic" />
          </feMerge>
        </filter>
      </defs>

      <circle cx="120" cy="120" r="104" class="gauge-bg-ring" />

      <path :d="trackPath" class="gauge-track" />
      <path
        :d="trackPath"
        class="gauge-value-arc"
        :stroke="`url(#${gradientId})`"
        :stroke-dasharray="ARC_LEN"
        :stroke-dashoffset="dashOffset"
        :filter="active ? `url(#${glowId})` : undefined"
      />

      <g v-for="(tick, i) in ticks" :key="`${scaleMax}-${i}`">
        <line
          :x1="tick.inner.x" :y1="tick.inner.y"
          :x2="tick.outer.x" :y2="tick.outer.y"
          class="tick-line"
          :class="{ major: tick.major }"
        />
        <text
          v-if="tick.major"
          :x="tick.labelPos.x" :y="tick.labelPos.y"
          class="tick-label"
          text-anchor="middle"
          dominant-baseline="middle"
        >{{ tick.val }}</text>
      </g>

      <g class="needle-group" :transform="`rotate(${needleAngle}, 120, 120)`">
        <polygon points="120,38 126,120 120,112 114,120" class="needle" :fill="colors.main" />
        <circle cx="120" cy="120" r="10" class="needle-hub" />
        <circle cx="120" cy="120" r="4" :fill="colors.main" />
      </g>
    </svg>

    <div class="gauge-readout">
      <div class="gauge-value" :class="{ pulsing: active }">
        {{ formatted }}
      </div>
      <div class="gauge-unit">{{ unit }}</div>
      <div class="gauge-label">{{ label }}</div>
      <div v-if="active" class="gauge-live">
        <span class="live-dot" />
        LIVE
      </div>
    </div>
  </div>
</template>

<style scoped>
.gauge-wrap {
  position: relative;
  width: min(100%, 280px);
  aspect-ratio: 1;
  margin: 0 auto;
  transition: opacity 0.4s ease, transform 0.4s ease;
}

.gauge-wrap.idle {
  opacity: var(--gauge-idle-opacity);
  transform: scale(0.96);
}

.gauge-wrap.active {
  opacity: 1;
  transform: scale(1);
}

.gauge-wrap.active .gauge-glow {
  opacity: 1;
  transform: scale(1);
}

.gauge-glow {
  position: absolute;
  inset: 8%;
  border-radius: 50%;
  opacity: 0;
  transform: scale(0.85);
  transition: opacity 0.5s, transform 0.5s;
  filter: blur(28px);
  pointer-events: none;
}

.gauge-svg {
  width: 100%;
  height: 100%;
  display: block;
  overflow: visible;
}

.gauge-bg-ring {
  fill: none;
  stroke: var(--gauge-ring);
  stroke-width: 1;
}

.gauge-track {
  fill: none;
  stroke: var(--gauge-track);
  stroke-width: 10;
  stroke-linecap: round;
}

.gauge-value-arc {
  fill: none;
  stroke-width: 10;
  stroke-linecap: round;
}

.tick-line {
  stroke: var(--gauge-tick);
  stroke-width: 1;
  transition: opacity 0.3s;
}

.tick-line.major {
  stroke: var(--gauge-tick-major);
  stroke-width: 1.5;
}

.tick-label {
  fill: var(--gauge-tick-label);
  font-size: 8px;
  font-weight: 500;
  transition: opacity 0.3s;
}

.needle {
  filter: drop-shadow(0 0 6px var(--gauge-needle-shadow));
}

.needle-hub {
  fill: var(--gauge-hub-fill);
  stroke: var(--gauge-hub-stroke);
  stroke-width: 1;
}

.gauge-readout {
  position: absolute;
  left: 50%;
  top: 54%;
  transform: translate(-50%, -50%);
  text-align: center;
  pointer-events: none;
  width: 70%;
}

.gauge-value {
  font-size: clamp(1.5rem, 5vw, 2.1rem);
  font-weight: 700;
  font-variant-numeric: tabular-nums;
  letter-spacing: -0.03em;
  line-height: 1.1;
  color: var(--gauge-value);
}

.gauge-value.pulsing {
  animation: value-pulse 1.2s ease-in-out infinite;
}

@keyframes value-pulse {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.85; }
}

.gauge-unit {
  font-size: 0.7rem;
  font-weight: 600;
  color: var(--text-tertiary);
  text-transform: uppercase;
  letter-spacing: 0.12em;
  margin-top: 0.15rem;
}

.gauge-label {
  font-size: 0.65rem;
  color: var(--text-muted);
  text-transform: uppercase;
  letter-spacing: 0.14em;
  margin-top: 0.25rem;
}

.gauge-live {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
  margin-top: 0.4rem;
  font-size: 0.6rem;
  font-weight: 700;
  letter-spacing: 0.18em;
  color: var(--accent-dl);
}

.download.active .gauge-live { color: var(--accent-dl); }
.upload.active .gauge-live { color: var(--accent-ul); }

.live-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: currentColor;
  animation: live-blink 1s ease-in-out infinite;
}

@keyframes live-blink {
  0%, 100% { opacity: 1; transform: scale(1); }
  50% { opacity: 0.4; transform: scale(0.8); }
}
</style>
