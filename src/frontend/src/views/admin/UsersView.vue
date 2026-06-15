<script setup lang="ts">
import { ref, onMounted, reactive } from 'vue'
import { api } from '@/api/client'
import type { User, UserInput } from '@/types'

const users = ref<User[]>([])
const loading = ref(true)
const showModal = ref(false)
const editingUser = ref<User | null>(null)
const saving = ref(false)
const error = ref('')

const emptyForm = (): UserInput & { email: string; password: string } => ({
  email: '',
  password: '',
  display_name: '',
  first_name: '',
  last_name: '',
  phone: '',
  department: '',
  position: '',
  notes: '',
  whatsapp_auth_enabled: false,
  role: 'user',
  is_active: true,
})

const form = reactive(emptyForm())

const roleLabels: Record<string, string> = {
  administrator: 'Администратор',
  operator: 'Оператор',
  viewer: 'Наблюдатель',
  user: 'Пользователь',
}

onMounted(loadUsers)

async function loadUsers() {
  loading.value = true
  users.value = await api.getUsers()
  loading.value = false
}

function openCreate() {
  editingUser.value = null
  Object.assign(form, emptyForm())
  error.value = ''
  showModal.value = true
}

function openEdit(user: User) {
  editingUser.value = user
  Object.assign(form, {
    email: user.email,
    password: '',
    display_name: user.display_name,
    first_name: user.first_name,
    last_name: user.last_name,
    phone: user.phone,
    department: user.department,
    position: user.position,
    notes: user.notes,
    whatsapp_auth_enabled: user.whatsapp_auth_enabled,
    role: user.role,
    is_active: user.is_active,
  })
  error.value = ''
  showModal.value = true
}

function closeModal() {
  showModal.value = false
  editingUser.value = null
}

function userPayload(): UserInput {
  const data: UserInput = {
    email: form.email,
    display_name: form.display_name,
    first_name: form.first_name,
    last_name: form.last_name,
    phone: form.phone,
    department: form.department,
    position: form.position,
    notes: form.notes,
    whatsapp_auth_enabled: form.whatsapp_auth_enabled,
    role: form.role,
    is_active: form.is_active,
  }
  if (form.password) {
    data.password = form.password
  }
  return data
}

async function saveUser() {
  error.value = ''
  saving.value = true
  try {
    if (editingUser.value) {
      const updated = await api.updateUser(editingUser.value.id, userPayload())
      const idx = users.value.findIndex(u => u.id === updated.id)
      if (idx >= 0) users.value[idx] = updated
    } else {
      const created = await api.createUser({ ...userPayload(), email: form.email, password: form.password })
      users.value.unshift(created)
    }
    closeModal()
  } catch (e: unknown) {
    error.value = e instanceof Error ? e.message : 'Ошибка сохранения'
  } finally {
    saving.value = false
  }
}

async function toggleActive(user: User) {
  const updated = await api.updateUser(user.id, {
    email: user.email,
    display_name: user.display_name,
    first_name: user.first_name,
    last_name: user.last_name,
    phone: user.phone,
    department: user.department,
    position: user.position,
    notes: user.notes,
    whatsapp_auth_enabled: user.whatsapp_auth_enabled,
    role: user.role,
    is_active: !user.is_active,
  })
  Object.assign(user, updated)
}

async function removeUser(user: User) {
  if (!confirm(`Удалить пользователя ${user.email}?`)) return
  await api.deleteUser(user.id)
  users.value = users.value.filter(u => u.id !== user.id)
}

function fullName(user: User) {
  const name = [user.first_name, user.last_name].filter(Boolean).join(' ')
  return name || user.display_name || '—'
}
</script>

<template>
  <div>
    <div class="header">
      <h1>Управление пользователями</h1>
      <button class="btn btn-primary" @click="openCreate">Добавить пользователя</button>
    </div>

    <div v-if="loading" class="card">Загрузка...</div>
    <div v-else class="card table-wrap">
      <table>
        <thead>
          <tr>
            <th>Email</th>
            <th>ФИО</th>
            <th>Телефон</th>
            <th>Отдел</th>
            <th>Должность</th>
            <th>WhatsApp</th>
            <th>Роль</th>
            <th>Статус</th>
            <th>Действия</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="user in users" :key="user.id">
            <td>{{ user.email }}</td>
            <td>{{ fullName(user) }}</td>
            <td>{{ user.phone || '—' }}</td>
            <td>{{ user.department || '—' }}</td>
            <td>{{ user.position || '—' }}</td>
            <td>
              <span :class="user.whatsapp_auth_enabled ? 'active' : 'inactive'">
                {{ user.whatsapp_auth_enabled ? 'Вкл' : 'Выкл' }}
              </span>
            </td>
            <td>{{ roleLabels[user.role] || user.role }}</td>
            <td>
              <span :class="user.is_active ? 'active' : 'inactive'">
                {{ user.is_active ? 'Активен' : 'Отключён' }}
              </span>
            </td>
            <td class="actions">
              <button class="btn btn-secondary" @click="openEdit(user)">Изменить</button>
              <button class="btn btn-secondary" @click="toggleActive(user)">
                {{ user.is_active ? 'Отключить' : 'Включить' }}
              </button>
              <button class="btn btn-danger" @click="removeUser(user)">Удалить</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <div v-if="showModal" class="modal-overlay" @click.self="closeModal">
      <div class="card modal">
        <h2>{{ editingUser ? 'Редактирование пользователя' : 'Новый пользователь' }}</h2>
        <form @submit.prevent="saveUser">
          <div class="form-grid">
            <div class="form-group">
              <label>Email *</label>
              <input v-model="form.email" type="email" required :disabled="!!editingUser" />
            </div>
            <div class="form-group">
              <label>{{ editingUser ? 'Новый пароль' : 'Пароль' }}</label>
              <input v-model="form.password" type="password" :placeholder="editingUser ? 'Оставьте пустым, чтобы не менять' : 'Необязательно'" />
            </div>
            <div class="form-group">
              <label>Отображаемое имя</label>
              <input v-model="form.display_name" type="text" />
            </div>
            <div class="form-group">
              <label>Имя</label>
              <input v-model="form.first_name" type="text" />
            </div>
            <div class="form-group">
              <label>Фамилия</label>
              <input v-model="form.last_name" type="text" />
            </div>
            <div class="form-group">
              <label>Телефон</label>
              <input v-model="form.phone" type="tel" placeholder="79001234567" />
            </div>
            <div class="form-group">
              <label>Отдел</label>
              <input v-model="form.department" type="text" />
            </div>
            <div class="form-group">
              <label>Должность</label>
              <input v-model="form.position" type="text" />
            </div>
            <div class="form-group">
              <label>Роль</label>
              <select v-model="form.role">
                <option value="user">Пользователь</option>
                <option value="viewer">Наблюдатель</option>
                <option value="operator">Оператор</option>
                <option value="administrator">Администратор</option>
              </select>
            </div>
            <div class="form-group checkbox-group">
              <label>
                <input v-model="form.is_active" type="checkbox" />
                Активен
              </label>
            </div>
            <div class="form-group checkbox-group">
              <label>
                <input v-model="form.whatsapp_auth_enabled" type="checkbox" :disabled="!form.phone" />
                Авторизация через WhatsApp
              </label>
            </div>
          </div>
          <div class="form-group">
            <label>Заметки (только для администратора)</label>
            <textarea v-model="form.notes" rows="3" />
          </div>
          <p v-if="error" class="error">{{ error }}</p>
          <div class="modal-actions">
            <button type="button" class="btn btn-secondary" @click="closeModal">Отмена</button>
            <button type="submit" class="btn btn-primary" :disabled="saving">
              {{ saving ? 'Сохранение...' : 'Сохранить' }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<style scoped>
.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 1.5rem;
  gap: 1rem;
  flex-wrap: wrap;
}

h1 { margin: 0; }

.table-wrap { overflow-x: auto; }

.actions {
  display: flex;
  gap: 0.5rem;
  flex-wrap: wrap;
}

.active { color: var(--success); }
.inactive { color: var(--text-muted); }

.modal-overlay {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 100;
  padding: 1rem;
}

.modal {
  width: 100%;
  max-width: 640px;
  max-height: 90vh;
  overflow-y: auto;
}

.modal h2 {
  margin-bottom: 1.5rem;
}

.form-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 1rem;
}

.checkbox-group label {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  cursor: pointer;
}

.checkbox-group input[type="checkbox"] {
  width: auto;
}

textarea {
  width: 100%;
  resize: vertical;
}

.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 0.5rem;
  margin-top: 1rem;
}
</style>
