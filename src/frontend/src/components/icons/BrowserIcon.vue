<script setup lang="ts">
import { computed } from 'vue'
import { browserIconUrl } from '@/lib/icons'

const props = withDefaults(defineProps<{
  browserKey?: string
  size?: number
  alt?: string
}>(), {
  size: 20,
})

const src = computed(() => browserIconUrl(props.browserKey))
const label = computed(() => props.alt || props.browserKey || 'browser')
</script>

<template>
  <img
    v-if="src"
    :src="src"
    :alt="label"
    class="browser-icon"
    :style="{ width: size + 'px', height: size + 'px' }"
  />
</template>

<style scoped>
.browser-icon {
  display: inline-block;
  object-fit: contain;
  vertical-align: middle;
  flex-shrink: 0;
}
</style>
