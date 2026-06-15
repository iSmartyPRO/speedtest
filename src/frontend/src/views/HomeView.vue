<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import SpeedTest from '@/components/SpeedTest.vue'

const { t } = useI18n()
</script>

<template>
  <div class="home">
    <header class="hero">
      <div class="hero-badge">{{ t('home.badge') }}</div>
      <h1 class="page-title">{{ t('home.title') }}</h1>
      <p class="page-subtitle">{{ t('home.subtitle') }}</p>
    </header>
    <SpeedTest />
  </div>
</template>

<style scoped>
.home {
  max-width: 960px;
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
  font-size: clamp(1.75rem, 4vw, 2.5rem);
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
  max-width: 480px;
  margin: 0 auto;
  line-height: 1.5;
}
</style>
