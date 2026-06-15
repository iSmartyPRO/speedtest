<script setup lang="ts">
import { computed } from 'vue'
import { flagUrl } from '@/lib/icons'

const props = withDefaults(defineProps<{
  code?: string
  size?: number
  alt?: string
}>(), {
  size: 20,
})

const src = computed(() => flagUrl(props.code))
const label = computed(() => props.alt || props.code?.toUpperCase() || '')
</script>

<template>
  <img
    v-if="src"
    :src="src"
    :alt="label"
    class="country-flag"
    :style="{ width: size + 'px', height: Math.round(size * 0.67) + 'px' }"
  />
  <span v-else class="flag-placeholder" :style="{ width: size + 'px', height: Math.round(size * 0.67) + 'px' }">🌐</span>
</template>

<style scoped>
.country-flag {
  display: inline-block;
  object-fit: cover;
  border-radius: 2px;
  box-shadow: 0 0 0 1px rgba(255, 255, 255, 0.1);
  vertical-align: middle;
}

.flag-placeholder {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: 0.75em;
  vertical-align: middle;
}
</style>
