export interface User {
  id: string
  email: string
  display_name: string
  first_name: string
  last_name: string
  phone: string
  department: string
  position: string
  notes: string
  whatsapp_auth_enabled: boolean
  role: 'administrator' | 'operator' | 'viewer' | 'user'
  is_active: boolean
  created_at: string
  updated_at: string
}

export interface UserInput {
  email?: string
  password?: string
  display_name?: string
  first_name?: string
  last_name?: string
  phone?: string
  department?: string
  position?: string
  notes?: string
  whatsapp_auth_enabled?: boolean
  role?: User['role']
  is_active?: boolean
}

export interface TokenPair {
  access_token: string
  refresh_token: string
  expires_in: number
}

export interface TestResult {
  id?: string
  download_mbps: number
  upload_mbps: number
  ping_ms: number
  jitter_ms: number
  packet_loss: number
  download_avg_mbps?: number
  download_min_mbps?: number
  download_max_mbps?: number
  download_median_mbps?: number
  download_stability?: number
  upload_avg_mbps?: number
  upload_min_mbps?: number
  upload_max_mbps?: number
  upload_median_mbps?: number
  upload_stability?: number
  ping_min_ms?: number
  ping_max_ms?: number
  ping_median_ms?: number
  client_ip?: string
  user_agent?: string
  browser?: string
  os?: string
  created_at?: string
}

export interface ClientInfo {
  ip: string
  ipv6?: string
  user_agent: string
  browser: string
  browser_key: string
  os: string
  os_key: string
  asn?: string
  isp?: string
  location?: string
  country_code?: string
  country_name?: string
  network_name?: string
  network_icon?: string
  is_custom_network?: boolean
}

export interface IPNetwork {
  id?: string
  name: string
  cidr: string
  description?: string
  country_code?: string
  asn?: string
  isp?: string
  location?: string
  icon_path?: string
  is_active: boolean
  created_at?: string
  updated_at?: string
}

export interface IPGeoData {
  ip_address: string
  country_code?: string
  country_name?: string
  city?: string
  asn?: string
  isp?: string
  source: string
  lookup_count: number
  first_seen: string
  last_seen: string
}

export interface Statistics {
  total_tests: number
  total_users: number
  avg_download_mbps: number
  avg_upload_mbps: number
  avg_ping_ms: number
  tests_today: number
}

export interface Setting {
  key: string
  value: string
  description?: string
  updated_at: string
}

export interface WhatsAppIntegration {
  enabled: boolean
  auth_enabled: boolean
  url: string
  api_key: string
}

export interface SMTPIntegration {
  enabled: boolean
  auth_enabled: boolean
  host: string
  port: string
  username: string
  password: string
  from: string
  tls: boolean
}

export interface TelegramIntegration {
  enabled: boolean
  auth_enabled: boolean
  bot_token: string
  chat_id: string
}

export interface AuthMethods {
  password: boolean
  email_otp: boolean
  whatsapp: boolean
}

export interface AuthSettings {
  password_enabled: boolean
  otp_ttl_minutes: number
  magic_link_ttl_minutes: number
  app_url: string
}

export interface IntegrationsConfig {
  whatsapp: WhatsAppIntegration
  smtp: SMTPIntegration
  telegram: TelegramIntegration
}

export interface IntegrationTestResult {
  success: boolean
  message: string
}

export interface AuditLog {
  id: string
  user_id?: string
  action: string
  details: string
  ip_address: string
  created_at: string
}

export interface ShareLink {
  token: string
  expires_at: string
  test_result_id: string
}

export interface SharedResult {
  result: TestResult
  expires_at: string
  shared_at: string
}

export interface LocaleInfo {
  code: string
  name: string
  native_name: string
}

export interface LocalesConfig {
  enabled: string[]
  order: string[]
  default_mode: 'auto' | 'fixed'
  default_locale: string
}

export interface LocalesPublic {
  locales: LocaleInfo[]
  default_mode: 'auto' | 'fixed'
  default_locale: string
}
