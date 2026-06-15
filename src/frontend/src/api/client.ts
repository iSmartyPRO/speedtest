import type { AuditLog, AuthMethods, AuthSettings, ClientInfo, IntegrationsConfig, IntegrationTestResult, IPGeoData, IPNetwork, LocalesConfig, LocalesPublic, Setting, ShareLink, SharedResult, Statistics, TestResult, TokenPair, User, UserInput } from '@/types'

const API_BASE = '/api/v1'

class ApiError extends Error {
  constructor(public status: number, message: string) {
    super(message)
  }
}

async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  const token = localStorage.getItem('access_token')
  const headers: Record<string, string> = {
    ...(options.headers as Record<string, string> || {}),
  }
  if (options.body && !headers['Content-Type']) {
    headers['Content-Type'] = 'application/json'
  }
  if (token) {
    headers['Authorization'] = `Bearer ${token}`
  }

  const res = await fetch(`${API_BASE}${path}`, { ...options, headers })
  if (!res.ok) {
    const data = await res.json().catch(() => ({ error: res.statusText }))
    throw new ApiError(res.status, data.error || 'Request failed')
  }
  if (res.status === 204) return undefined as T
  const contentType = res.headers.get('content-type') || ''
  if (contentType.includes('text/csv')) {
    return (await res.text()) as T
  }
  return res.json()
}

export const api = {
  getAuthMethods() {
    return request<AuthMethods>('/auth/methods')
  },

  register(email: string, password: string, displayName: string) {
    return request<User>('/auth/register', {
      method: 'POST',
      body: JSON.stringify({ email, password, display_name: displayName }),
    })
  },

  login(email: string, password: string) {
    return request<{ tokens: TokenPair; user: User }>('/auth/login', {
      method: 'POST',
      body: JSON.stringify({ email, password }),
    })
  },

  requestWhatsAppOTP(phone: string) {
    return request<{ message: string }>('/auth/whatsapp/request', {
      method: 'POST',
      body: JSON.stringify({ phone }),
    })
  },

  verifyWhatsAppOTP(phone: string, code: string) {
    return request<{ tokens: TokenPair; user: User }>('/auth/whatsapp/verify', {
      method: 'POST',
      body: JSON.stringify({ phone, code }),
    })
  },

  requestEmailOTP(email: string) {
    return request<{ message: string }>('/auth/email/request', {
      method: 'POST',
      body: JSON.stringify({ email }),
    })
  },

  verifyEmailOTP(email: string, code: string) {
    return request<{ tokens: TokenPair; user: User }>('/auth/email/verify', {
      method: 'POST',
      body: JSON.stringify({ email, code }),
    })
  },

  verifyEmailMagicLink(token: string) {
    return request<{ tokens: TokenPair; user: User }>('/auth/email/verify-link', {
      method: 'POST',
      body: JSON.stringify({ token }),
    })
  },

  refresh(refreshToken: string) {
    return request<TokenPair>('/auth/refresh', {
      method: 'POST',
      body: JSON.stringify({ refresh_token: refreshToken }),
    })
  },

  logout(refreshToken: string, accessToken?: string) {
    const headers: Record<string, string> = {
      'Content-Type': 'application/json',
    }
    const token = accessToken || localStorage.getItem('access_token')
    if (token) {
      headers['Authorization'] = `Bearer ${token}`
    }
    return fetch(`${API_BASE}/auth/logout`, {
      method: 'POST',
      headers,
      body: JSON.stringify({ refresh_token: refreshToken }),
    }).then(async (res) => {
      if (!res.ok) {
        const data = await res.json().catch(() => ({ error: res.statusText }))
        throw new ApiError(res.status, data.error || 'Request failed')
      }
      return undefined
    })
  },

  getClientInfo() {
    return request<ClientInfo>('/speedtest/client-info')
  },

  ping() {
    return request<{ ping_ms: number }>('/speedtest/ping')
  },

  saveResult(result: TestResult) {
    return request<TestResult>('/speedtest/results', {
      method: 'POST',
      body: JSON.stringify(result),
    })
  },

  getHistory(limit = 50, offset = 0) {
    return request<TestResult[]>(`/history?limit=${limit}&offset=${offset}`)
  },

  exportHistory() {
    return request<string>('/history/export')
  },

  getProfile() {
    return request<User>('/users/me')
  },

  updateProfile(data: { display_name?: string; first_name?: string; last_name?: string; phone?: string }) {
    return request<User>('/users/me', {
      method: 'PUT',
      body: JSON.stringify(data),
    })
  },

  changePassword(oldPassword: string, newPassword: string) {
    return request('/users/me/password', {
      method: 'PUT',
      body: JSON.stringify({ old_password: oldPassword, new_password: newPassword }),
    })
  },

  getDashboard() {
    return request<Statistics>('/admin/dashboard')
  },

  getUsers(limit = 50, offset = 0) {
    return request<User[]>(`/admin/users?limit=${limit}&offset=${offset}`)
  },

  updateUser(id: string, data: UserInput) {
    return request<User>(`/admin/users/${id}`, {
      method: 'PUT',
      body: JSON.stringify(data),
    })
  },

  createUser(data: UserInput & { email: string }) {
    return request<User>('/admin/users', {
      method: 'POST',
      body: JSON.stringify(data),
    })
  },

  deleteUser(id: string) {
    return request(`/admin/users/${id}`, { method: 'DELETE' })
  },

  getSettings() {
    return request<Setting[]>('/settings')
  },

  getIntegrations() {
    return request<IntegrationsConfig>('/settings/integrations')
  },

  updateIntegrations(config: IntegrationsConfig) {
    return request<IntegrationsConfig>('/settings/integrations', {
      method: 'PUT',
      body: JSON.stringify(config),
    })
  },

  getAuthSettings() {
    return request<AuthSettings>('/settings/auth')
  },

  updateAuthSettings(settings: AuthSettings) {
    return request<AuthSettings>('/settings/auth', {
      method: 'PUT',
      body: JSON.stringify(settings),
    })
  },

  testIntegration(type: 'whatsapp' | 'smtp' | 'telegram', config: IntegrationsConfig, target = '') {
    const token = localStorage.getItem('access_token')
    return fetch(`${API_BASE}/settings/integrations/test`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
      },
      body: JSON.stringify({ type, config, target }),
    }).then(async (res) => {
      const data = await res.json().catch(() => ({ success: false, message: 'Request failed' }))
      return data as IntegrationTestResult
    })
  },

  updateSetting(key: string, value: string, description = '') {
    return request(`/settings/${key}`, {
      method: 'PUT',
      body: JSON.stringify({ value, description }),
    })
  },

  getAuditLogs(limit = 50, offset = 0) {
    return request<AuditLog[]>(`/admin/logs?limit=${limit}&offset=${offset}`)
  },

  getAdminHistory(limit = 50, offset = 0) {
    return request<TestResult[]>(`/admin/history?limit=${limit}&offset=${offset}`)
  },

  getNetworks(limit = 100, offset = 0) {
    return request<IPNetwork[]>(`/admin/networks?limit=${limit}&offset=${offset}`)
  },

  createNetwork(network: IPNetwork) {
    return request<IPNetwork>('/admin/networks', {
      method: 'POST',
      body: JSON.stringify(network),
    })
  },

  updateNetwork(id: string, network: IPNetwork) {
    return request<IPNetwork>(`/admin/networks/${id}`, {
      method: 'PUT',
      body: JSON.stringify(network),
    })
  },

  deleteNetwork(id: string) {
    return request(`/admin/networks/${id}`, { method: 'DELETE' })
  },

  uploadNetworkIcon(file: File) {
    const form = new FormData()
    form.append('icon', file)
    const token = localStorage.getItem('access_token')
    return fetch(`${API_BASE}/admin/networks/icon`, {
      method: 'POST',
      headers: token ? { Authorization: `Bearer ${token}` } : {},
      body: form,
    }).then(async (res) => {
      if (!res.ok) throw new ApiError(res.status, 'Upload failed')
      return res.json() as Promise<{ icon_path: string }>
    })
  },

  getNetworkIcons() {
    return request<{ uploaded: string[] }>('/admin/networks/icons')
  },

  getGeoData(limit = 50, offset = 0) {
    return request<IPGeoData[]>(`/admin/networks/geodata?limit=${limit}&offset=${offset}`)
  },

  getGeoStats() {
    return request<Record<string, number>>('/admin/networks/geostats')
  },

  createShare(resultId: string) {
    return request<ShareLink>(`/speedtest/results/${resultId}/share`, { method: 'POST' })
  },

  getSharedResult(token: string) {
    return request<SharedResult>(`/share/${token}`)
  },

  getShareTTL() {
    return request<{ ttl_days: number }>('/share/settings/ttl')
  },

  getLocales() {
    return request<LocalesPublic>('/locales')
  },

  getLocalesSettings() {
    return request<LocalesConfig>('/settings/locales')
  },

  updateLocalesSettings(config: LocalesConfig) {
    return request<LocalesConfig>('/settings/locales', {
      method: 'PUT',
      body: JSON.stringify(config),
    })
  },
}

export { ApiError }
