<script setup lang="ts">
import { computed } from 'vue'
import { osIconUrl } from '@/lib/icons'

const props = withDefaults(defineProps<{
  osKey?: string
  size?: number
  alt?: string
}>(), {
  size: 20,
})

const src = computed(() => osIconUrl(props.osKey))
const label = computed(() => props.alt || props.osKey || 'os')
</script>

<template>
  <img
    v-if="src"
    :src="src"
    :alt="label"
    class="os-icon"
    :style="{ width: size + 'px', height: size + 'px' }"
  />
</template>

<style scoped>
.os-icon {
  display: inline-block;
  object-fit: contain;
  vertical-align: middle;
  flex-shrink: 0;
}
</style>
