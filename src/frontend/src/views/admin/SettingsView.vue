<script setup lang="ts">
import { ref, onMounted, reactive, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { api } from '@/api/client'
import { useLocaleStore } from '@/stores/locale'
import { SUPPORTED_LOCALE_CODES } from '@/i18n'
import type { AuthSettings, IntegrationsConfig, IntegrationTestResult, LocalesConfig, Setting } from '@/types'

const { t } = useI18n()
const localeStore = useLocaleStore()

const SECRET_MASK = '••••••••'

type Tab = 'general' | 'integrations' | 'languages'

const activeTab = ref<Tab>('integrations')
const settings = ref<Setting[]>([])
const newKey = ref('')
const newValue = ref('')
const newDescription = ref('')
const message = ref('')
const error = ref('')
const saving = ref(false)

const integrations = reactive<IntegrationsConfig>({
  whatsapp: { enabled: false, auth_enabled: false, url: '', api_key: '' },
  smtp: { enabled: false, auth_enabled: false, host: '', port: '587', username: '', password: '', from: '', tls: true },
  telegram: { enabled: false, auth_enabled: false, bot_token: '', chat_id: '' },
})

const authSettings = reactive<AuthSettings>({
  password_enabled: true,
  otp_ttl_minutes: 5,
  magic_link_ttl_minutes: 5,
  app_url: '',
})

const localesConfig = reactive<LocalesConfig>({
  enabled: [...SUPPORTED_LOCALE_CODES],
  order: [...SUPPORTED_LOCALE_CODES],
  default_mode: 'auto',
  default_locale: 'ru',
})

const generalSettings = computed(() =>
  settings.value.filter(s =>
    !s.key.startsWith('integration.') &&
    !s.key.startsWith('auth.') &&
    s.key !== 'share.ttl_days' &&
    s.key !== 'locales.config'
  )
)

const orderedLocales = computed(() =>
  localesConfig.order.filter(code => localesConfig.enabled.includes(code))
)

const shareTtlDays = ref('10')
const shareTtlDescription = ref('')

const testTargets = reactive({
  whatsapp: '',
  smtp: '',
})

const testState = reactive<Record<string, { loading: boolean; success: boolean | null; message: string }>>({
  whatsapp: { loading: false, success: null, message: '' },
  smtp: { loading: false, success: null, message: '' },
  telegram: { loading: false, success: null, message: '' },
})

onMounted(async () => {
  shareTtlDescription.value = t('admin.settingsPage.shareTtl')
  const [allSettings, integrationConfig, authConfig, locales] = await Promise.all([
    api.getSettings(),
    api.getIntegrations(),
    api.getAuthSettings(),
    api.getLocalesSettings(),
  ])
  settings.value = allSettings
  Object.assign(integrations, integrationConfig)
  Object.assign(authSettings, authConfig)
  Object.assign(localesConfig, locales)
  const shareSetting = allSettings.find(s => s.key === 'share.ttl_days')
  if (shareSetting) {
    shareTtlDays.value = shareSetting.value
    if (shareSetting.description) shareTtlDescription.value = shareSetting.description
  }
})

function isLocaleEnabled(code: string) {
  return localesConfig.enabled.includes(code)
}

function toggleLocale(code: string) {
  if (isLocaleEnabled(code)) {
    if (localesConfig.enabled.length <= 1) {
      error.value = t('admin.settingsPage.languages.atLeastOne')
      return
    }
    localesConfig.enabled = localesConfig.enabled.filter(c => c !== code)
    localesConfig.order = localesConfig.order.filter(c => c !== code)
  } else {
    localesConfig.enabled.push(code)
    if (!localesConfig.order.includes(code)) {
      localesConfig.order.push(code)
    }
  }
  error.value = ''
}

function moveLocale(code: string, dir: -1 | 1) {
  const order = [...localesConfig.order.filter(c => localesConfig.enabled.includes(c))]
  const idx = order.indexOf(code)
  const next = idx + dir
  if (idx < 0 || next < 0 || next >= order.length) return
  ;[order[idx], order[next]] = [order[next], order[idx]]
  const disabled = localesConfig.order.filter(c => !localesConfig.enabled.includes(c))
  localesConfig.order = [...order, ...disabled]
}

async function saveLocales() {
  error.value = ''
  message.value = ''
  saving.value = true
  try {
    if (localesConfig.enabled.length === 0) {
      error.value = t('admin.settingsPage.languages.atLeastOne')
      return
    }
    if (!localesConfig.enabled.includes(localesConfig.default_locale)) {
      localesConfig.default_locale = localesConfig.order.find(c => localesConfig.enabled.includes(c)) || localesConfig.enabled[0]
    }
    await localeStore.saveAdmin({ ...localesConfig })
    message.value = t('admin.settingsPage.languages.saved')
  } catch (e: unknown) {
    error.value = e instanceof Error ? e.message : t('admin.settingsPage.saveError')
  } finally {
    saving.value = false
  }
}

async function saveSetting(key: string, value: string, description: string) {
  await api.updateSetting(key, value, description)
  message.value = t('admin.settingsPage.settingSaved')
}

async function addSetting() {
  if (!newKey.value) return
  await api.updateSetting(newKey.value, newValue.value, newDescription.value)
  settings.value.push({
    key: newKey.value,
    value: newValue.value,
    description: newDescription.value,
    updated_at: new Date().toISOString(),
  })
  newKey.value = ''
  newValue.value = ''
  newDescription.value = ''
  message.value = t('admin.settingsPage.settingAdded')
}

async function saveShareTTL() {
  await api.updateSetting('share.ttl_days', shareTtlDays.value, shareTtlDescription.value)
  message.value = t('admin.settingsPage.shareTtlSaved')
}

async function saveAuthSettings() {
  error.value = ''
  message.value = ''
  saving.value = true
  try {
    const updated = await api.updateAuthSettings({ ...authSettings })
    Object.assign(authSettings, updated)
    message.value = t('admin.settingsPage.auth.saved')
  } catch (e: unknown) {
    error.value = e instanceof Error ? e.message : t('admin.settingsPage.saveError')
  } finally {
    saving.value = false
  }
}

async function saveIntegrations() {
  error.value = ''
  message.value = ''
  saving.value = true
  try {
    const updated = await api.updateIntegrations({ ...integrations })
    Object.assign(integrations, updated)
    message.value = t('admin.settingsPage.integrationsSaved')
  } catch (e: unknown) {
    error.value = e instanceof Error ? e.message : t('admin.settingsPage.saveError')
  } finally {
    saving.value = false
  }
}

async function testIntegration(type: 'whatsapp' | 'smtp' | 'telegram') {
  const state = testState[type]
  state.loading = true
  state.success = null
  state.message = ''
  error.value = ''

  const target = type === 'whatsapp' ? testTargets.whatsapp : type === 'smtp' ? testTargets.smtp : ''

  try {
    const result: IntegrationTestResult = await api.testIntegration(type, { ...integrations }, target)
    state.success = result.success
    state.message = result.message
  } catch (e: unknown) {
    state.success = false
    state.message = e instanceof Error ? e.message : t('admin.settingsPage.testError')
  } finally {
    state.loading = false
  }
}
</script>

<template>
  <div>
    <h1>{{ t('admin.settingsPage.title') }}</h1>

    <div class="tabs">
      <button type="button" :class="{ active: activeTab === 'integrations' }" @click="activeTab = 'integrations'">
        {{ t('admin.settingsPage.tabs.integrations') }}
      </button>
      <button type="button" :class="{ active: activeTab === 'general' }" @click="activeTab = 'general'">
        {{ t('admin.settingsPage.tabs.general') }}
      </button>
      <button type="button" :class="{ active: activeTab === 'languages' }" @click="activeTab = 'languages'">
        {{ t('admin.settingsPage.tabs.languages') }}
      </button>
    </div>

    <p v-if="message" class="success-msg">{{ message }}</p>
    <p v-if="error" class="error">{{ error }}</p>

    <div v-if="activeTab === 'integrations'" class="integrations">
      <div class="card integration-card auth-settings-card">
        <h2>{{ t('admin.settingsPage.auth.title') }}</h2>
        <p class="hint">{{ t('admin.settingsPage.auth.hint') }}</p>
        <div class="form-grid">
          <label class="auth-toggle">
            <input v-model="authSettings.password_enabled" type="checkbox" />
            {{ t('admin.settingsPage.auth.passwordEnabled') }}
          </label>
          <div class="form-group">
            <label>{{ t('admin.settingsPage.auth.otpTtl') }}</label>
            <input v-model.number="authSettings.otp_ttl_minutes" type="number" min="1" max="60" />
            <small>{{ t('admin.settingsPage.auth.otpTtlHint') }}</small>
          </div>
          <div class="form-group">
            <label>{{ t('admin.settingsPage.auth.linkTtl') }}</label>
            <input v-model.number="authSettings.magic_link_ttl_minutes" type="number" min="1" max="60" />
            <small>{{ t('admin.settingsPage.auth.linkTtlHint') }}</small>
          </div>
          <div class="form-group" style="grid-column: 1 / -1">
            <label>{{ t('admin.settingsPage.auth.appUrl') }}</label>
            <input v-model="authSettings.app_url" type="url" placeholder="https://speedtest.example.com" />
            <small>{{ t('admin.settingsPage.auth.appUrlHint') }}</small>
          </div>
        </div>
        <div class="actions" style="margin-top: 1rem">
          <button type="button" class="btn btn-primary" :disabled="saving" @click="saveAuthSettings">
            {{ saving ? t('common.loading') : t('common.save') }}
          </button>
        </div>
      </div>

      <form @submit.prevent="saveIntegrations">
        <div class="card integration-card">
          <div class="card-header">
            <h2>{{ t('admin.settingsPage.whatsapp.title') }}</h2>
            <label class="toggle">
              <input v-model="integrations.whatsapp.enabled" type="checkbox" />
              {{ t('admin.settingsPage.integrationEnabled') }}
            </label>
          </div>
          <p class="hint">{{ t('admin.settingsPage.whatsapp.hint') }}</p>
          <label class="auth-toggle">
            <input v-model="integrations.whatsapp.auth_enabled" type="checkbox" />
            {{ t('admin.settingsPage.authEnabled') }} — {{ t('admin.settingsPage.whatsapp.authHint') }}
          </label>
          <div class="form-grid">
            <div class="form-group">
              <label>URL API</label>
              <input
                v-model="integrations.whatsapp.url"
                type="url"
                placeholder="https://your-gateway.example.com/api/messages/external/send"
              />
            </div>
            <div class="form-group">
              <label>API-ключ</label>
              <input
                v-model="integrations.whatsapp.api_key"
                type="password"
                :placeholder="SECRET_MASK"
                autocomplete="off"
              />
              <small>Оставьте «{{ SECRET_MASK }}», чтобы не менять сохранённый ключ</small>
            </div>
          </div>
          <div class="test-block">
            <div class="form-group">
              <label>Тестовый номер</label>
              <input v-model="testTargets.whatsapp" type="tel" placeholder="79001234567" />
              <small>Номер в международном формате, только цифры</small>
            </div>
            <button
              type="button"
              class="btn btn-secondary"
              :disabled="testState.whatsapp.loading"
              @click="testIntegration('whatsapp')"
            >
              {{ testState.whatsapp.loading ? 'Отправка…' : 'Тестировать' }}
            </button>
            <div
              v-if="testState.whatsapp.message"
              class="test-result"
              :class="testState.whatsapp.success ? 'test-result--ok' : 'test-result--fail'"
            >
              <span class="test-result-icon" aria-hidden="true">{{ testState.whatsapp.success ? '✓' : '✕' }}</span>
              <span class="test-result-text">{{ testState.whatsapp.message }}</span>
            </div>
          </div>
        </div>

        <div class="card integration-card">
          <div class="card-header">
            <h2>{{ t('admin.settingsPage.smtp.title') }}</h2>
            <label class="toggle">
              <input v-model="integrations.smtp.enabled" type="checkbox" />
              {{ t('admin.settingsPage.integrationEnabled') }}
            </label>
          </div>
          <p class="hint">{{ t('admin.settingsPage.smtp.hint') }}</p>
          <label class="auth-toggle">
            <input v-model="integrations.smtp.auth_enabled" type="checkbox" />
            {{ t('admin.settingsPage.authEnabled') }} — {{ t('admin.settingsPage.smtp.authHint') }}
          </label>
          <div class="form-grid">
            <div class="form-group">
              <label>SMTP хост</label>
              <input v-model="integrations.smtp.host" type="text" placeholder="smtp.example.com" />
            </div>
            <div class="form-group">
              <label>Порт</label>
              <input v-model="integrations.smtp.port" type="text" placeholder="587" />
            </div>
            <div class="form-group">
              <label>Пользователь</label>
              <input v-model="integrations.smtp.username" type="text" autocomplete="off" />
            </div>
            <div class="form-group">
              <label>Пароль</label>
              <input
                v-model="integrations.smtp.password"
                type="password"
                :placeholder="SECRET_MASK"
                autocomplete="off"
              />
            </div>
            <div class="form-group">
              <label>Отправитель (From)</label>
              <input v-model="integrations.smtp.from" type="email" placeholder="noreply@example.com" />
            </div>
            <div class="form-group checkbox-group">
              <label>
                <input v-model="integrations.smtp.tls" type="checkbox" />
                Использовать TLS
              </label>
            </div>
          </div>
          <div class="test-block">
            <div class="form-group">
              <label>Тестовый email</label>
              <input v-model="testTargets.smtp" type="email" placeholder="admin@example.com" />
            </div>
            <button
              type="button"
              class="btn btn-secondary"
              :disabled="testState.smtp.loading"
              @click="testIntegration('smtp')"
            >
              {{ testState.smtp.loading ? 'Отправка…' : 'Тестировать' }}
            </button>
            <div
              v-if="testState.smtp.message"
              class="test-result"
              :class="testState.smtp.success ? 'test-result--ok' : 'test-result--fail'"
            >
              <span class="test-result-icon" aria-hidden="true">{{ testState.smtp.success ? '✓' : '✕' }}</span>
              <span class="test-result-text">{{ testState.smtp.message }}</span>
            </div>
          </div>
        </div>

        <div class="card integration-card">
          <div class="card-header">
            <h2>{{ t('admin.settingsPage.telegram.title') }}</h2>
            <label class="toggle">
              <input v-model="integrations.telegram.enabled" type="checkbox" />
              {{ t('admin.settingsPage.integrationEnabled') }}
            </label>
          </div>
          <p class="hint">{{ t('admin.settingsPage.telegram.hint') }}</p>
          <label class="auth-toggle">
            <input v-model="integrations.telegram.auth_enabled" type="checkbox" />
            {{ t('admin.settingsPage.authEnabled') }} — {{ t('admin.settingsPage.telegram.authHint') }}
          </label>
          <div class="form-grid">
            <div class="form-group">
              <label>Bot Token</label>
              <input
                v-model="integrations.telegram.bot_token"
                type="password"
                :placeholder="SECRET_MASK"
                autocomplete="off"
              />
            </div>
            <div class="form-group">
              <label>Chat ID</label>
              <input v-model="integrations.telegram.chat_id" type="text" placeholder="-1001234567890" />
              <small>ID чата или канала для уведомлений по умолчанию</small>
            </div>
          </div>
          <div class="test-block">
            <button
              type="button"
              class="btn btn-secondary"
              :disabled="testState.telegram.loading"
              @click="testIntegration('telegram')"
            >
              {{ testState.telegram.loading ? 'Отправка…' : 'Тестировать' }}
            </button>
            <div
              v-if="testState.telegram.message"
              class="test-result"
              :class="testState.telegram.success ? 'test-result--ok' : 'test-result--fail'"
            >
              <span class="test-result-icon" aria-hidden="true">{{ testState.telegram.success ? '✓' : '✕' }}</span>
              <span class="test-result-text">{{ testState.telegram.message }}</span>
            </div>
            <small class="test-hint">Сообщение будет отправлено в Chat ID из настроек выше</small>
          </div>
        </div>

        <div class="actions">
          <button type="submit" class="btn btn-primary" :disabled="saving">
            {{ saving ? 'Сохранение...' : 'Сохранить интеграции' }}
          </button>
        </div>
      </form>
    </div>

    <div v-else-if="activeTab === 'languages'" class="languages-tab">
      <div class="card">
        <h2>{{ t('admin.settingsPage.languages.title') }}</h2>
        <p class="hint">{{ t('admin.settingsPage.languages.hint') }}</p>

        <h3 class="section-title">{{ t('admin.settingsPage.languages.available') }}</h3>
        <div class="locale-checkboxes">
          <label v-for="code in SUPPORTED_LOCALE_CODES" :key="code" class="locale-check">
            <input type="checkbox" :checked="isLocaleEnabled(code)" @change="toggleLocale(code)" />
            <span>{{ t(`localeNames.${code}`) }} ({{ code }})</span>
          </label>
        </div>

        <h3 class="section-title">{{ t('admin.settingsPage.languages.order') }}</h3>
        <p class="hint">{{ t('admin.settingsPage.languages.orderHint') }}</p>
        <ul class="locale-order-list">
          <li v-for="code in orderedLocales" :key="code" class="locale-order-item">
            <span>{{ t(`localeNames.${code}`) }}</span>
            <div class="locale-order-actions">
              <button type="button" class="btn btn-secondary btn-sm" @click="moveLocale(code, -1)">
                {{ t('admin.settingsPage.languages.moveUp') }}
              </button>
              <button type="button" class="btn btn-secondary btn-sm" @click="moveLocale(code, 1)">
                {{ t('admin.settingsPage.languages.moveDown') }}
              </button>
            </div>
          </li>
        </ul>

        <h3 class="section-title">{{ t('admin.settingsPage.languages.defaultMode') }}</h3>
        <div class="default-mode">
          <label class="radio">
            <input v-model="localesConfig.default_mode" type="radio" value="auto" />
            {{ t('admin.settingsPage.languages.modeAuto') }}
          </label>
          <label class="radio">
            <input v-model="localesConfig.default_mode" type="radio" value="fixed" />
            {{ t('admin.settingsPage.languages.modeFixed') }}
          </label>
        </div>

        <div v-if="localesConfig.default_mode === 'fixed'" class="form-group" style="margin-top: 1rem">
          <label>{{ t('admin.settingsPage.languages.defaultLocale') }}</label>
          <select v-model="localesConfig.default_locale">
            <option v-for="code in orderedLocales" :key="code" :value="code">
              {{ t(`localeNames.${code}`) }}
            </option>
          </select>
        </div>

        <div class="actions" style="margin-top: 1.5rem">
          <button type="button" class="btn btn-primary" :disabled="saving" @click="saveLocales">
            {{ saving ? t('common.loading') : t('common.save') }}
          </button>
        </div>
      </div>
    </div>

    <div v-else>
      <div class="card share-settings" style="margin-bottom: 1.5rem">
        <h2>Поделиться результатами</h2>
        <p class="hint">Срок действия публичных ссылок на результаты тестов</p>
        <div class="form-row">
          <div class="form-group">
            <label>Срок действия ссылки (дней)</label>
            <input v-model="shareTtlDays" type="number" min="1" max="365" />
            <small>По умолчанию: 10 дней. Новые ссылки создаются с этим сроком.</small>
          </div>
          <button type="button" class="btn btn-primary" @click="saveShareTTL">Сохранить</button>
        </div>
      </div>

      <div class="card" style="margin-bottom: 1.5rem">
        <h2>Добавить настройку</h2>
        <div class="form-row">
          <div class="form-group">
            <label>Ключ</label>
            <input v-model="newKey" placeholder="setting_key" />
          </div>
          <div class="form-group">
            <label>Значение</label>
            <input v-model="newValue" placeholder="value" />
          </div>
          <div class="form-group">
            <label>Описание</label>
            <input v-model="newDescription" placeholder="описание" />
          </div>
          <button class="btn btn-primary" @click="addSetting">Добавить</button>
        </div>
      </div>

      <div v-if="generalSettings.length === 0" class="card">Нет настроек</div>
      <div v-else class="settings-list">
        <div v-for="s in generalSettings" :key="s.key" class="card setting-item">
          <div class="form-group">
            <label>{{ s.key }}</label>
            <input v-model="s.value" />
            <small v-if="s.description">{{ s.description }}</small>
          </div>
          <button class="btn btn-secondary" @click="saveSetting(s.key, s.value, s.description || '')">
            Сохранить
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
h1 { margin-bottom: 1.5rem; }

.tabs {
  display: flex;
  gap: 0.5rem;
  margin-bottom: 1.5rem;
}

.tabs button {
  padding: 0.5rem 1.25rem;
  border: 1px solid var(--border);
  background: transparent;
  border-radius: 6px;
  cursor: pointer;
  color: var(--text-muted);
}

.tabs button.active {
  background: var(--primary);
  color: #fff;
  border-color: var(--primary);
}

.success-msg {
  color: var(--success);
  margin-bottom: 1rem;
}

.integrations {
  display: flex;
  flex-direction: column;
  gap: 1.5rem;
}

.integration-card h2 {
  font-size: 1.1rem;
  margin: 0;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 0.5rem;
}

.toggle {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  font-size: 0.875rem;
  cursor: pointer;
}

.toggle input { width: auto; }

.auth-toggle {
  display: flex;
  align-items: flex-start;
  gap: 0.5rem;
  margin-bottom: 1rem;
  padding: 0.75rem 1rem;
  border: 1px solid var(--border);
  border-radius: 8px;
  font-size: 0.875rem;
  cursor: pointer;
  background: color-mix(in srgb, var(--primary) 6%, transparent);
}

.auth-toggle input {
  width: auto;
  margin-top: 0.15rem;
  flex-shrink: 0;
}

.hint {
  color: var(--text-muted);
  font-size: 0.875rem;
  margin-bottom: 1rem;
}

.form-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
  gap: 1rem;
}

.checkbox-group label {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  cursor: pointer;
}

.checkbox-group input { width: auto; }

small {
  color: var(--text-muted);
  display: block;
  margin-top: 0.25rem;
  font-size: 0.75rem;
}

.actions {
  display: flex;
  justify-content: flex-end;
}

.test-block {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-end;
  gap: 0.75rem 1rem;
  margin-top: 1.25rem;
  padding-top: 1.25rem;
  border-top: 1px solid var(--border);
}

.test-block .form-group {
  flex: 1;
  min-width: 200px;
  margin: 0;
}

.test-result {
  width: 100%;
  display: flex;
  align-items: flex-start;
  gap: 0.625rem;
  margin: 0;
  padding: 0.75rem 1rem;
  border-radius: 8px;
  font-size: 0.875rem;
  line-height: 1.45;
}

.test-result--ok {
  background: color-mix(in srgb, var(--success) 14%, transparent);
  border: 1px solid color-mix(in srgb, var(--success) 40%, transparent);
  color: var(--success);
}

.test-result--fail {
  background: color-mix(in srgb, var(--danger, #ef4444) 12%, transparent);
  border: 1px solid color-mix(in srgb, var(--danger, #ef4444) 35%, transparent);
  color: #fca5a5;
}

.test-result-icon {
  flex-shrink: 0;
  width: 1.25rem;
  height: 1.25rem;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-weight: 700;
  font-size: 0.75rem;
  border-radius: 50%;
}

.test-result--ok .test-result-icon {
  background: var(--success);
  color: #052e16;
}

.test-result--fail .test-result-icon {
  background: var(--danger, #ef4444);
  color: #fff;
}

.test-result-text {
  flex: 1;
  padding-top: 0.1rem;
}

.test-hint {
  width: 100%;
  margin: 0;
}

.share-settings h2 {
  font-size: 1rem;
  margin-bottom: 0.25rem;
}

h2 { font-size: 1rem; margin-bottom: 1rem; }
.form-row { display: flex; gap: 1rem; align-items: flex-end; flex-wrap: wrap; }
.form-row .form-group { flex: 1; min-width: 150px; }
.settings-list { display: flex; flex-direction: column; gap: 1rem; }
.setting-item { display: flex; gap: 1rem; align-items: flex-end; }
.setting-item .form-group { flex: 1; }

.languages-tab .section-title {
  font-size: 0.9rem;
  margin: 1.25rem 0 0.5rem;
  color: var(--text-muted);
}

.locale-checkboxes {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
  gap: 0.5rem;
}

.locale-check {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  cursor: pointer;
}

.locale-check input { width: auto; }

.locale-order-list {
  list-style: none;
  padding: 0;
  margin: 0;
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.locale-order-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  padding: 0.625rem 0.875rem;
  border: 1px solid var(--border);
  border-radius: 8px;
}

.locale-order-actions {
  display: flex;
  gap: 0.35rem;
}

.btn-sm {
  padding: 0.25rem 0.5rem;
  font-size: 0.75rem;
}

.default-mode {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.radio {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  cursor: pointer;
}

.radio input { width: auto; }
</style>
