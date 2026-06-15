<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { api } from '@/api/client'
import CountryFlag from '@/components/icons/CountryFlag.vue'
import NetworkIconPicker from '@/components/NetworkIconPicker.vue'
import type { IPGeoData, IPNetwork } from '@/types'

const networks = ref<IPNetwork[]>([])
const geoData = ref<IPGeoData[]>([])
const geoStats = ref<Record<string, number>>({})
const loading = ref(true)
const saving = ref(false)
const error = ref('')
const activeTab = ref<'networks' | 'geodata'>('networks')
const showForm = ref(false)
const editingId = ref<string | null>(null)

const form = ref<IPNetwork>({
  name: '',
  cidr: '',
  description: '',
  country_code: '',
  asn: '',
  isp: '',
  location: '',
  icon_path: '',
  is_active: true,
})

async function load() {
  loading.value = true
  error.value = ''
  const results = await Promise.allSettled([
    api.getNetworks(),
    api.getGeoData(100),
    api.getGeoStats(),
  ])
  const [netsResult, geoResult, statsResult] = results

  if (netsResult.status === 'fulfilled') {
    networks.value = netsResult.value ?? []
  } else {
    error.value = 'Не удалось загрузить список сетей'
  }

  if (geoResult.status === 'fulfilled') {
    geoData.value = geoResult.value ?? []
  } else if (!error.value) {
    error.value = 'Не удалось загрузить собранные IP'
  }

  if (statsResult.status === 'fulfilled') {
    geoStats.value = statsResult.value ?? {}
  }

  loading.value = false
}

function resetForm() {
  form.value = {
    name: '', cidr: '', description: '', country_code: '',
    asn: '', isp: '', location: '', icon_path: '', is_active: true,
  }
  editingId.value = null
  showForm.value = false
}
function editNetwork(n: IPNetwork) {
  form.value = { ...n }
  editingId.value = n.id || null
  showForm.value = true
}

async function saveNetwork() {
  if (!form.value.name || !form.value.cidr) {
    error.value = 'Укажите название и CIDR'
    return
  }
  saving.value = true
  error.value = ''
  try {
    if (editingId.value) {
      await api.updateNetwork(editingId.value, form.value)
    } else {
      await api.createNetwork(form.value)
    }
    resetForm()
    await load()
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Ошибка сохранения'
  } finally {
    saving.value = false
  }
}

async function removeNetwork(id: string) {
  if (!confirm('Удалить сеть?')) return
  try {
    await api.deleteNetwork(id)
    await load()
  } catch {
    error.value = 'Ошибка удаления'
  }
}

onMounted(load)
</script>

<template>
  <div class="networks-view">
    <div class="header">
      <h1>IP-сети и геоданные</h1>
      <p class="subtitle">Управление собственными сетями и просмотр собранных данных по IP-адресам</p>
    </div>

    <div class="tabs">
      <button type="button" :class="{ active: activeTab === 'networks' }" @click="activeTab = 'networks'">
        Сети ({{ networks.length }})
      </button>
      <button type="button" :class="{ active: activeTab === 'geodata' }" @click="activeTab = 'geodata'">
        Собранные IP ({{ geoData.length }})
      </button>
    </div>

    <div v-if="Object.keys(geoStats).length" class="stats-bar">
      <span v-for="(count, code) in geoStats" :key="code" class="stat-chip">
        <CountryFlag :code="code" :size="16" />
        {{ code }}: {{ count }}
      </span>
    </div>

    <p v-if="error" class="error">{{ error }}</p>

    <div v-if="activeTab === 'networks'">
      <div class="toolbar">
        <button class="btn-primary" @click="showForm = !showForm; editingId = null">
          {{ showForm ? 'Отмена' : '+ Добавить сеть' }}
        </button>
      </div>

      <form v-if="showForm" class="network-form card" @submit.prevent="saveNetwork">
        <h3>{{ editingId ? 'Редактировать сеть' : 'Новая сеть' }}</h3>
        <div class="form-grid">
          <label>
            Название *
            <input v-model="form.name" required placeholder="Корпоративная сеть" />
          </label>
          <label>
            CIDR *
            <input v-model="form.cidr" required placeholder="10.0.0.0/8" />
          </label>
          <label>
            Код страны
            <input v-model="form.country_code" maxlength="2" placeholder="RU" />
          </label>
          <label>
            Локация
            <input v-model="form.location" placeholder="Москва" />
          </label>
          <label>
            ASN
            <input v-model="form.asn" placeholder="AS12345" />
          </label>
          <label>
            Провайдер
            <input v-model="form.isp" placeholder="ООО Провайдер" />
          </label>
          <label class="full">
            Описание
            <input v-model="form.description" placeholder="Описание сети / проекта" />
          </label>
          <label class="full">
            Иконка сети
            <NetworkIconPicker v-model="form.icon_path" />
          </label>
          <label class="checkbox">
            <input v-model="form.is_active" type="checkbox" />
            Активна
          </label>
        </div>
        <button type="submit" class="btn-primary" :disabled="saving">
          {{ saving ? 'Сохранение…' : 'Сохранить' }}
        </button>
      </form>

      <div v-if="loading" class="loading">Загрузка…</div>
      <div v-else-if="!networks.length" class="empty">Сети не добавлены</div>
      <table v-else class="data-table">
        <thead>
          <tr>
            <th></th>
            <th>Название</th>
            <th>CIDR</th>
            <th>Страна</th>
            <th>Провайдер</th>
            <th>Статус</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="n in networks" :key="n.id">
            <td>
              <img v-if="n.icon_path" :src="n.icon_path" alt="" class="table-icon" />
              <CountryFlag v-else-if="n.country_code" :code="n.country_code" :size="18" />
            </td>
            <td>
              <strong>{{ n.name }}</strong>
              <span v-if="n.description" class="desc">{{ n.description }}</span>
            </td>
            <td class="mono">{{ n.cidr }}</td>
            <td>{{ n.country_code || n.location || '—' }}</td>
            <td>{{ n.isp || '—' }}</td>
            <td>
              <span :class="['badge', n.is_active ? 'active' : 'inactive']">
                {{ n.is_active ? 'Активна' : 'Отключена' }}
              </span>
            </td>
            <td class="actions">
              <button class="btn-sm" @click="editNetwork(n)">Изменить</button>
              <button class="btn-sm danger" @click="removeNetwork(n.id!)">Удалить</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <div v-if="activeTab === 'geodata'">
      <p class="hint">Данные собираются автоматически при каждом обращении пользователя к сервису</p>
      <div v-if="loading" class="loading">Загрузка…</div>
      <div v-else-if="!geoData.length" class="empty">Данные ещё не собраны</div>
      <table v-else class="data-table">
        <thead>
          <tr>
            <th></th>
            <th>IP-адрес</th>
            <th>Страна</th>
            <th>Провайдер</th>
            <th>Источник</th>
            <th>Запросов</th>
            <th>Последний визит</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="g in geoData" :key="g.ip_address">
            <td><CountryFlag v-if="g.country_code" :code="g.country_code" :size="18" /></td>
            <td class="mono">{{ g.ip_address }}</td>
            <td>{{ g.country_name || g.country_code || '—' }}</td>
            <td>{{ g.isp || '—' }}</td>
            <td><span class="badge">{{ g.source }}</span></td>
            <td>{{ g.lookup_count }}</td>
            <td>{{ new Date(g.last_seen).toLocaleString('ru') }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<style scoped>
.networks-view h1 { font-size: 1.5rem; margin-bottom: 0.25rem; }
.subtitle { color: var(--text-muted); margin-bottom: 1.5rem; font-size: 0.9rem; }

.tabs {
  display: flex;
  gap: 0.5rem;
  margin-bottom: 1rem;
}

.tabs button {
  padding: 0.5rem 1rem;
  border: 1px solid var(--border);
  border-radius: 8px;
  background: transparent;
  color: var(--text-muted);
  cursor: pointer;
}

.tabs button.active {
  background: var(--bg-card);
  color: var(--primary);
  border-color: var(--primary);
}

.stats-bar {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  margin-bottom: 1rem;
}

.stat-chip {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
  padding: 0.25rem 0.6rem;
  border-radius: 6px;
  background: rgba(255,255,255,0.04);
  font-size: 0.8rem;
}

.toolbar { margin-bottom: 1rem; }

.network-form {
  margin-bottom: 1.5rem;
  padding: 1.25rem;
}

.network-form h3 { margin-bottom: 1rem; font-size: 1rem; }

.form-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 1rem;
  margin-bottom: 1rem;
}

.form-grid label {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
  font-size: 0.8rem;
  color: var(--text-muted);
}

.form-grid label.full { grid-column: 1 / -1; }
.form-grid label.checkbox { flex-direction: row; align-items: center; }

.form-grid input[type="text"],
.form-grid input:not([type="checkbox"]):not([type="file"]) {
  padding: 0.5rem 0.75rem;
  border: 1px solid var(--border);
  border-radius: 8px;
  background: var(--bg);
  color: inherit;
  font-size: 0.9rem;
}

.preview-img, .table-icon {
  width: 24px;
  height: 24px;
  object-fit: contain;
  border-radius: 4px;
}

.data-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 0.85rem;
}

.data-table th, .data-table td {
  padding: 0.65rem 0.75rem;
  border-bottom: 1px solid var(--border);
  text-align: left;
}

.data-table th {
  color: var(--text-muted);
  font-size: 0.7rem;
  text-transform: uppercase;
}

.mono { font-family: ui-monospace, monospace; font-size: 0.8rem; }
.desc { display: block; font-size: 0.75rem; color: var(--text-muted); }

.badge {
  display: inline-block;
  padding: 0.15rem 0.5rem;
  border-radius: 4px;
  font-size: 0.75rem;
  background: rgba(255,255,255,0.06);
}

.badge.active { background: rgba(74, 222, 128, 0.15); color: #4ade80; }
.badge.inactive { background: rgba(248, 113, 113, 0.15); color: #f87171; }

.actions { display: flex; gap: 0.35rem; }
.btn-sm {
  padding: 0.25rem 0.5rem;
  font-size: 0.75rem;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: transparent;
  color: inherit;
  cursor: pointer;
}
.btn-sm.danger { color: #f87171; border-color: rgba(248,113,113,0.3); }

.error { color: #f87171; margin-bottom: 1rem; }
.loading, .empty { color: var(--text-muted); padding: 2rem; text-align: center; }
.hint { color: var(--text-muted); font-size: 0.85rem; margin-bottom: 1rem; }

@media (max-width: 700px) {
  .form-grid { grid-template-columns: 1fr; }
}
</style>
