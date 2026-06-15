<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { api } from '@/api/client'
import { NETWORK_ICONS } from '@/lib/icons/network-icons'

const props = defineProps<{
  modelValue: string
}>()

const emit = defineEmits<{
  'update:modelValue': [value: string]
}>()

const uploadedIcons = ref<string[]>([])
const uploading = ref(false)
const uploadError = ref('')
const activeTab = ref<'preset' | 'uploaded' | 'file'>('preset')

const selectedPath = computed({
  get: () => props.modelValue,
  set: (value: string) => emit('update:modelValue', value),
})

onMounted(async () => {
  try {
    const res = await api.getNetworkIcons()
    uploadedIcons.value = res.uploaded
  } catch {
    uploadedIcons.value = []
  }
})

function selectIcon(path: string) {
  selectedPath.value = path
  uploadError.value = ''
}

async function onFileSelect(e: Event) {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  uploading.value = true
  uploadError.value = ''
  try {
    const { icon_path } = await api.uploadNetworkIcon(file)
    if (!uploadedIcons.value.includes(icon_path)) {
      uploadedIcons.value = [icon_path, ...uploadedIcons.value]
    }
    selectedPath.value = icon_path
    activeTab.value = 'uploaded'
  } catch (err) {
    uploadError.value = err instanceof Error ? err.message : 'Ошибка загрузки'
  } finally {
    uploading.value = false
    input.value = ''
  }
}

function iconLabel(path: string) {
  const preset = NETWORK_ICONS.find((i) => i.path === path)
  if (preset) return preset.name
  const name = path.split('/').pop() || path
  return name.length > 20 ? `${name.slice(0, 8)}…${name.slice(-8)}` : name
}
</script>

<template>
  <div class="icon-picker">
    <div class="tabs">
      <button type="button" :class="{ active: activeTab === 'preset' }" @click="activeTab = 'preset'">
        Готовые ({{ NETWORK_ICONS.length }})
      </button>
      <button type="button" :class="{ active: activeTab === 'uploaded' }" @click="activeTab = 'uploaded'">
        Загруженные ({{ uploadedIcons.length }})
      </button>
      <button type="button" :class="{ active: activeTab === 'file' }" @click="activeTab = 'file'">
        Загрузить файл
      </button>
    </div>

    <div v-if="selectedPath" class="current">
      <img :src="selectedPath" alt="" class="current-img" />
      <span>{{ iconLabel(selectedPath) }}</span>
      <button type="button" class="clear-btn" @click="selectIcon('')">Сбросить</button>
    </div>

    <div v-if="activeTab === 'preset'" class="grid">
      <button
        v-for="icon in NETWORK_ICONS"
        :key="icon.id"
        type="button"
        class="icon-btn"
        :class="{ selected: selectedPath === icon.path }"
        :title="icon.name"
        @click="selectIcon(icon.path)"
      >
        <img :src="icon.path" :alt="icon.name" />
        <span>{{ icon.name }}</span>
      </button>
    </div>

    <div v-else-if="activeTab === 'uploaded'" class="grid">
      <p v-if="!uploadedIcons.length" class="empty">Нет загруженных иконок</p>
      <button
        v-for="path in uploadedIcons"
        :key="path"
        type="button"
        class="icon-btn"
        :class="{ selected: selectedPath === path }"
        :title="iconLabel(path)"
        @click="selectIcon(path)"
      >
        <img :src="path" :alt="iconLabel(path)" />
        <span>{{ iconLabel(path) }}</span>
      </button>
    </div>

    <div v-else class="upload-panel">
      <label class="upload-label">
        <input type="file" accept=".svg,.png,.jpg,.jpeg,.webp" :disabled="uploading" @change="onFileSelect" />
        <span>{{ uploading ? 'Загрузка…' : 'Выбрать файл (SVG, PNG, JPG, WebP)' }}</span>
      </label>
      <p class="hint">Файл сохранится на сервере и появится во вкладке «Загруженные»</p>
      <p v-if="uploadError" class="error">{{ uploadError }}</p>
    </div>
  </div>
</template>

<style scoped>
.icon-picker {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}

.tabs {
  display: flex;
  gap: 0.35rem;
  flex-wrap: wrap;
}

.tabs button {
  padding: 0.35rem 0.75rem;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: transparent;
  color: var(--text-muted);
  font-size: 0.75rem;
  cursor: pointer;
}

.tabs button.active {
  background: var(--primary);
  color: #fff;
  border-color: var(--primary);
}

.current {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0.5rem 0.75rem;
  border: 1px solid var(--border);
  border-radius: 8px;
  background: rgba(255, 255, 255, 0.03);
  font-size: 0.8rem;
}

.current-img {
  width: 28px;
  height: 28px;
  object-fit: contain;
}

.clear-btn {
  margin-left: auto;
  padding: 0.2rem 0.5rem;
  border: 1px solid var(--border);
  border-radius: 4px;
  background: transparent;
  color: var(--text-muted);
  font-size: 0.7rem;
  cursor: pointer;
}

.grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(88px, 1fr));
  gap: 0.5rem;
  max-height: 220px;
  overflow-y: auto;
  padding: 0.25rem;
  border: 1px solid var(--border);
  border-radius: 8px;
}

.icon-btn {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 0.35rem;
  padding: 0.5rem 0.25rem;
  border: 1px solid transparent;
  border-radius: 8px;
  background: rgba(255, 255, 255, 0.02);
  cursor: pointer;
  color: var(--text-muted);
  font-size: 0.65rem;
  line-height: 1.2;
  text-align: center;
}

.icon-btn:hover {
  border-color: var(--border);
  background: rgba(255, 255, 255, 0.05);
}

.icon-btn.selected {
  border-color: var(--primary);
  background: rgba(99, 102, 241, 0.12);
  color: var(--primary);
}

.icon-btn img {
  width: 28px;
  height: 28px;
  object-fit: contain;
}

.icon-btn span {
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.upload-panel {
  padding: 0.75rem;
  border: 1px dashed var(--border);
  border-radius: 8px;
}

.upload-label {
  display: inline-flex;
  align-items: center;
  gap: 0.5rem;
  cursor: pointer;
  font-size: 0.85rem;
}

.upload-label input {
  display: none;
}

.hint {
  margin-top: 0.5rem;
  font-size: 0.75rem;
  color: var(--text-muted);
}

.empty {
  grid-column: 1 / -1;
  text-align: center;
  color: var(--text-muted);
  font-size: 0.8rem;
  padding: 1rem;
}

.error {
  color: #f87171;
  font-size: 0.8rem;
  margin-top: 0.5rem;
}
</style>
