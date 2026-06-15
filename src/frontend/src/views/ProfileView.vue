<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { api } from '@/api/client'
import { useAuthStore } from '@/stores/auth'

const { t } = useI18n()
const auth = useAuthStore()
const displayName = ref('')
const firstName = ref('')
const lastName = ref('')
const phone = ref('')
const oldPassword = ref('')
const newPassword = ref('')
const message = ref('')
const error = ref('')

onMounted(async () => {
  await auth.fetchProfile()
  syncFromUser()
})

function syncFromUser() {
  displayName.value = auth.user?.display_name || ''
  firstName.value = auth.user?.first_name || ''
  lastName.value = auth.user?.last_name || ''
  phone.value = auth.user?.phone || ''
}

async function saveProfile() {
  error.value = ''
  message.value = ''
  try {
    await api.updateProfile({
      display_name: displayName.value,
      first_name: firstName.value,
      last_name: lastName.value,
      phone: phone.value,
    })
    await auth.fetchProfile()
    message.value = t('profile.profileUpdated')
  } catch {
    error.value = t('profile.profileUpdateError')
  }
}

async function changePassword() {
  error.value = ''
  message.value = ''
  try {
    await api.changePassword(oldPassword.value, newPassword.value)
    oldPassword.value = ''
    newPassword.value = ''
    message.value = t('profile.passwordChanged')
  } catch {
    error.value = t('profile.passwordChangeError')
  }
}
</script>

<template>
  <div class="container">
    <h1>{{ t('profile.title') }}</h1>
    <div class="grid">
      <div class="card">
        <h2>{{ t('profile.settings') }}</h2>
        <div class="form-group">
          <label>{{ t('auth.email') }}</label>
          <input :value="auth.user?.email" disabled />
        </div>
        <div class="form-group">
          <label>{{ t('profile.displayName') }}</label>
          <input v-model="displayName" type="text" />
        </div>
        <div class="form-group">
          <label>{{ t('profile.firstName') }}</label>
          <input v-model="firstName" type="text" />
        </div>
        <div class="form-group">
          <label>{{ t('profile.lastName') }}</label>
          <input v-model="lastName" type="text" />
        </div>
        <div class="form-group">
          <label>{{ t('profile.phone') }}</label>
          <input v-model="phone" type="tel" placeholder="79001234567" />
          <small v-if="auth.user?.whatsapp_auth_enabled" class="wa-hint">
            {{ t('profile.whatsappHint') }}
          </small>
        </div>
        <button class="btn btn-primary" @click="saveProfile">{{ t('common.save') }}</button>
      </div>
      <div class="card">
        <h2>{{ t('profile.changePassword') }}</h2>
        <div class="form-group">
          <label>{{ t('profile.currentPassword') }}</label>
          <input v-model="oldPassword" type="password" />
        </div>
        <div class="form-group">
          <label>{{ t('profile.newPassword') }}</label>
          <input v-model="newPassword" type="password" />
        </div>
        <button class="btn btn-primary" @click="changePassword">{{ t('profile.updatePassword') }}</button>
      </div>
    </div>
    <p v-if="message" style="color: var(--success); margin-top: 1rem">{{ message }}</p>
    <p v-if="error" class="error">{{ error }}</p>
  </div>
</template>

<style scoped>
.container {
  max-width: 900px;
  margin: 0 auto;
  padding: 0 1.5rem;
}

h1 {
  margin-bottom: 1.5rem;
}

.grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
  gap: 1.5rem;
}

h2 {
  font-size: 1.1rem;
  margin-bottom: 1rem;
}

.wa-hint {
  display: block;
  margin-top: 0.25rem;
  color: var(--success);
  font-size: 0.75rem;
}
</style>
