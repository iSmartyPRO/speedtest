<script setup lang="ts">
import { nextTick, onMounted, ref, watch } from 'vue'

const props = withDefaults(
  defineProps<{
    modelValue?: string
    length?: number
    disabled?: boolean
    error?: boolean
  }>(),
  {
    modelValue: '',
    length: 6,
    disabled: false,
    error: false,
  },
)

const emit = defineEmits<{
  'update:modelValue': [value: string]
  complete: [value: string]
}>()

const digits = ref<string[]>([])
const inputs = ref<HTMLInputElement[]>([])
const autofillRef = ref<HTMLInputElement | null>(null)
const shake = ref(false)

function syncDigitsFromValue(value: string) {
  const arr = Array.from({ length: props.length }, () => '')
  value
    .replace(/\D/g, '')
    .slice(0, props.length)
    .split('')
    .forEach((ch, i) => {
      arr[i] = ch
    })
  digits.value = arr
}

function focusAt(index: number) {
  if (props.disabled) return
  nextTick(() => {
    inputs.value[index]?.focus()
    inputs.value[index]?.select()
  })
}

function emitValue() {
  const value = digits.value.join('')
  emit('update:modelValue', value)
  if (value.length === props.length && digits.value.every((d) => d !== '')) {
    emit('complete', value)
  }
}

function fillFromString(str: string, start = 0) {
  const chars = str.replace(/\D/g, '').slice(0, props.length - start)
  chars.split('').forEach((ch, i) => {
    const idx = start + i
    if (idx < props.length) digits.value[idx] = ch
  })
  emitValue()
  const nextEmpty = digits.value.findIndex((d) => d === '')
  focusAt(nextEmpty === -1 ? props.length - 1 : nextEmpty)
}

function onInput(index: number, e: Event) {
  const input = e.target as HTMLInputElement
  const val = input.value.replace(/\D/g, '')

  if (!val) {
    digits.value[index] = ''
    input.value = ''
    emitValue()
    return
  }

  if (val.length > 1) {
    fillFromString(val, index)
    input.value = digits.value[index] || ''
    return
  }

  digits.value[index] = val[0]
  input.value = val[0]
  emitValue()

  if (index < props.length - 1) {
    focusAt(index + 1)
  }
}

function onKeydown(index: number, e: KeyboardEvent) {
  if (e.key === 'Backspace') {
    e.preventDefault()
    if (digits.value[index]) {
      digits.value[index] = ''
      emitValue()
      return
    }
    if (index > 0) {
      digits.value[index - 1] = ''
      emitValue()
      focusAt(index - 1)
    }
    return
  }

  if (e.key === 'ArrowLeft' && index > 0) {
    e.preventDefault()
    focusAt(index - 1)
    return
  }

  if (e.key === 'ArrowRight' && index < props.length - 1) {
    e.preventDefault()
    focusAt(index + 1)
  }
}

function onPaste(e: ClipboardEvent) {
  e.preventDefault()
  fillFromString(e.clipboardData?.getData('text') || '', 0)
}

function onAutofill(e: Event) {
  const value = (e.target as HTMLInputElement).value
  if (!value) return
  fillFromString(value, 0)
  ;(e.target as HTMLInputElement).value = ''
}

function clear() {
  syncDigitsFromValue('')
  emit('update:modelValue', '')
  focusAt(0)
}

defineExpose({ clear, focus: () => focusAt(0) })

watch(
  () => props.modelValue,
  (val) => {
    const next = val || ''
    if (next === digits.value.join('')) return
    syncDigitsFromValue(next)
  },
  { immediate: true },
)

watch(
  () => props.error,
  (hasError) => {
    if (!hasError) return
    shake.value = true
    window.setTimeout(() => {
      shake.value = false
    }, 500)
  },
)

onMounted(() => {
  if (!props.disabled) {
    focusAt(0)
    autofillRef.value?.focus()
    autofillRef.value?.blur()
    focusAt(0)
  }
})
</script>

<template>
  <div class="otp-wrap" :class="{ 'otp-wrap--shake': shake, 'otp-wrap--disabled': disabled }">
    <input
      ref="autofillRef"
      class="otp-autofill"
      type="text"
      inputmode="numeric"
      autocomplete="one-time-code"
      tabindex="-1"
      aria-hidden="true"
      @input="onAutofill"
    />
    <div class="otp-row" role="group" aria-label="Код подтверждения">
      <input
        v-for="(_, index) in length"
        :key="index"
        :ref="(el) => { if (el) inputs[index] = el as HTMLInputElement }"
        class="otp-cell"
        :class="{
          'otp-cell--filled': !!digits[index],
          'otp-cell--active': false,
          'otp-cell--error': error,
        }"
        type="text"
        inputmode="numeric"
        pattern="[0-9]*"
        maxlength="1"
        :value="digits[index]"
        :disabled="disabled"
        :aria-label="`Цифра ${index + 1}`"
        @input="onInput(index, $event)"
        @keydown="onKeydown(index, $event)"
        @paste="onPaste"
        @focus="($event.target as HTMLInputElement).select()"
      />
    </div>
  </div>
</template>

<style scoped>
.otp-wrap {
  position: relative;
}

.otp-autofill {
  position: absolute;
  opacity: 0;
  width: 1px;
  height: 1px;
  pointer-events: none;
  left: 0;
  top: 0;
}

.otp-row {
  display: flex;
  gap: 0.625rem;
  justify-content: center;
}

.otp-cell {
  width: 3rem;
  height: 3.5rem;
  padding: 0;
  text-align: center;
  font-size: 1.5rem;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  letter-spacing: 0.02em;
  border-radius: 12px;
  border: 2px solid var(--border);
  background: linear-gradient(180deg, rgba(255, 255, 255, 0.04) 0%, rgba(255, 255, 255, 0.01) 100%);
  color: var(--text);
  transition:
    border-color 0.2s ease,
    box-shadow 0.2s ease,
    transform 0.15s ease,
    background 0.2s ease;
  caret-color: transparent;
}

.otp-cell:hover:not(:disabled) {
  border-color: color-mix(in srgb, var(--otp-accent, var(--primary)) 50%, var(--border));
}

.otp-cell:focus {
  outline: none;
  border-color: var(--otp-accent, var(--primary));
  box-shadow:
    0 0 0 3px color-mix(in srgb, var(--otp-accent, var(--primary)) 22%, transparent),
    0 8px 24px color-mix(in srgb, var(--otp-accent, var(--primary)) 18%, transparent);
  transform: translateY(-1px);
  background: color-mix(in srgb, var(--otp-accent, var(--primary)) 8%, var(--bg));
}

.otp-cell--filled {
  border-color: color-mix(in srgb, var(--otp-accent, var(--primary)) 45%, var(--border));
  background: color-mix(in srgb, var(--otp-accent, var(--primary)) 6%, var(--bg));
}

.otp-cell--error {
  border-color: var(--danger);
  animation: otp-error-flash 0.45s ease;
}

.otp-wrap--disabled .otp-cell {
  opacity: 0.55;
  cursor: not-allowed;
}

.otp-wrap--shake .otp-row {
  animation: otp-shake 0.45s ease;
}

@keyframes otp-shake {
  0%,
  100% {
    transform: translateX(0);
  }
  20% {
    transform: translateX(-6px);
  }
  40% {
    transform: translateX(6px);
  }
  60% {
    transform: translateX(-4px);
  }
  80% {
    transform: translateX(4px);
  }
}

@keyframes otp-error-flash {
  0%,
  100% {
    box-shadow: none;
  }
  50% {
    box-shadow: 0 0 0 3px color-mix(in srgb, var(--danger) 25%, transparent);
  }
}

@media (max-width: 420px) {
  .otp-row {
    gap: 0.45rem;
  }

  .otp-cell {
    width: 2.6rem;
    height: 3.1rem;
    font-size: 1.35rem;
    border-radius: 10px;
  }
}
</style>
