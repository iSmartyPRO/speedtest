import { cpSync, existsSync, mkdirSync, readdirSync, writeFileSync } from 'node:fs'
import { join, dirname } from 'node:path'
import { fileURLToPath } from 'node:url'

const root = join(dirname(fileURLToPath(import.meta.url)), '..')
const browsersDest = join(root, 'public/icons/browsers')
const osDest = join(root, 'public/icons/os')
const networksDest = join(root, 'public/icons/networks')
const deviconSrc = join(root, 'node_modules/devicon/icons')
const simpleIconsSrc = join(root, 'node_modules/simple-icons/icons')
const browsersManifest = join(root, 'src/lib/icons/browser-codes.ts')
const osManifest = join(root, 'src/lib/icons/os-codes.ts')
const networksManifest = join(root, 'src/lib/icons/network-icons.ts')

const BROWSER_LOGOS_API = 'https://api.github.com/repos/alrra/browser-logos/contents/src?ref=main'
const BROWSER_RAW = 'https://raw.githubusercontent.com/alrra/browser-logos/main/src'

const EXTRA_BROWSERS = [
  ['ie', 'archive/internet-explorer_9-11/internet-explorer_9-11.svg'],
]

const SIMPLE_ICON_BROWSER_SUPPLEMENT = {
  yandex: 'yandexcloud',
  'yandex-alpha': 'yandexcloud',
  'yandex-beta': 'yandexcloud',
  'yandex-lite': 'yandexcloud',
  tor: 'torbrowser',
  'tor-alpha': 'torbrowser',
  'tor-nightly': 'torbrowser',
}

const DEVICON_OS = [
  'almalinux', 'alpinelinux', 'android', 'apple', 'archlinux', 'artixlinux',
  'centos', 'debian', 'fedora', 'kalilinux', 'linux', 'linuxmint',
  'opensuse', 'redhat', 'rockylinux', 'ubuntu', 'windows11', 'windows8', 'chrome',
]

const SIMPLE_ICONS_OS_RE = /linux|ubuntu|debian|fedora|bsd|android|apple|windows|chrome|mint|arch|centos|redhat|opensuse|suse|nixos|elementary|manjaro|popos|zorin|kali|alpine|asahi|garuda|void|solus|gentoo|freebsd|tails|qubes|postmarketos|endeavouros|deepin|coreos|zorinos/i

const NETWORK_SIMPLE_ICONS = {
  cloudflare: 'Cloudflare',
  googlecloud: 'Google Cloud',
  digitalocean: 'DigitalOcean',
  hetzner: 'Hetzner',
  ovh: 'OVH',
  vultr: 'Vultr',
  upcloud: 'UpCloud',
  alibabacloud: 'Alibaba Cloud',
  yandexcloud: 'Yandex Cloud',
  docker: 'Docker',
  kubernetes: 'Kubernetes',
  nginx: 'Nginx',
  apache: 'Apache',
  openvpn: 'OpenVPN',
  protonvpn: 'Proton VPN',
  expressvpn: 'ExpressVPN',
  nordvpn: 'NordVPN',
  wireguard: 'WireGuard',
  cisco: 'Cisco',
  junipernetworks: 'Juniper',
  paloaltonetworks: 'Palo Alto',
  mikrotik: 'MikroTik',
  vmware: 'VMware',
  proxmox: 'Proxmox',
  openstack: 'OpenStack',
  nextcloud: 'Nextcloud',
  linuxserver: 'Linux Server',
  cloudinary: 'Cloudinary',
  bisecthosting: 'BisectHosting',
  hostinger: 'Hostinger',
  cloudways: 'Cloudways',
  firewalla: 'Firewalla',
  openrouter: 'OpenRouter',
}

const NETWORK_DEVICON_ICONS = {
  amazonwebservices: 'Amazon AWS',
  azure: 'Microsoft Azure',
  googlecloud: 'Google Cloud',
  cloudflare: 'Cloudflare',
  docker: 'Docker',
  kubernetes: 'Kubernetes',
  nginx: 'Nginx',
  apache: 'Apache',
  redis: 'Redis',
  postgresql: 'PostgreSQL',
  networkx: 'Сеть Python',
}

const CUSTOM_NETWORK_SVGS = {
  office: {
    name: 'Офис',
    svg: '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="#60a5fa"><path d="M4 21V3h10v6h6v12H4zm2-2h4v-4H6v4zm0-6h4V7H6v6zm6 6h4v-4h-4v4zm0-6h4V7h-4v6z"/></svg>',
  },
  datacenter: {
    name: 'Дата-центр',
    svg: '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="#34d399"><path d="M4 4h16a1 1 0 011 1v4a1 1 0 01-1 1H4a1 1 0 01-1-1V5a1 1 0 011-1zm0 7h16a1 1 0 011 1v4a1 1 0 01-1 1H4a1 1 0 01-1-1v-4a1 1 0 011-1zm2 2v2h2v-2H6zm0-8v2h2V5H6zm12 8v2h2v-2h-2zm0-8v2h2V5h-2zM4 18h16a1 1 0 011 1v1a1 1 0 01-1 1H4a1 1 0 01-1-1v-1a1 1 0 011-1zm2 1v1h2v-1H6z"/></svg>',
  },
  wifi: {
    name: 'Wi-Fi',
    svg: '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="#a78bfa"><path d="M12 18a2 2 0 100-4 2 2 0 000 4zm-4.24-2.83a6 6 0 018.48 0l1.42-1.42a8 8 0 00-11.32 0l1.42 1.42zm-3.54-3.53a11 11 0 0115.56 0l1.42-1.42a13 13 0 00-18.4 0l1.42 1.42zM1.39 7.58a16 16 0 0121.22 0l1.42-1.42a18 18 0 00-24.06 0l1.42 1.42z"/></svg>',
  },
  lan: {
    name: 'Локальная сеть',
    svg: '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="#22d3ee"><path d="M12 2a2 2 0 012 2c0 .74-.4 1.39-1 1.73V7h3a2 2 0 012 2v1h1a2 2 0 110 4h-1v1a2 2 0 01-2 2h-3v1.27c.6.34 1 .99 1 1.73a2 2 0 11-4 0c0-.74.4-1.39 1-1.73V15H9a2 2 0 01-2-2v-1H6a2 2 0 110-4h1v-1a2 2 0 012-2h3V5.73A2 2 0 0112 2zm-5 8v1h10v-1H7z"/></svg>',
  },
  'home-network': {
    name: 'Домашняя сеть',
    svg: '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="#fbbf24"><path d="M12 3l9 8h-3v9h-5v-6H11v6H6v-9H3l9-8zm0 2.84L7.1 11H9v7h2v-5h2v5h2v-7h1.9L12 5.84z"/></svg>',
  },
  corporate: {
    name: 'Корпоративная сеть',
    svg: '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="#818cf8"><path d="M3 21V8l9-5 9 5v13H3zm2-2h14V9.2L12 5.55 5 9.2V19zm3-3h3v-3H8v3zm5 0h3v-3h-3v3zm-5-4h3v-3H8v3zm5 0h3v-3h-3v3z"/></svg>',
  },
  shield: {
    name: 'Защищённая сеть',
    svg: '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="#4ade80"><path d="M12 2l8 3v6c0 5.25-3.5 9.74-8 11-4.5-1.26-8-5.75-8-11V5l8-3zm0 2.18L6 6.3v4.7c0 4.17 2.84 7.8 6 8.87 3.16-1.07 6-4.7 6-8.87V6.3l-6-2.12z"/></svg>',
  },
  globe: {
    name: 'Интернет',
    svg: '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="#38bdf8"><path d="M12 2a10 10 0 100 20 10 10 0 000-20zm7.93 9h-3.4a15.7 15.7 0 00-1.1-4.58A8.03 8.03 0 0119.93 11zM12 4c.95 1.56 1.66 3.42 2.03 5.4H9.97C10.34 7.42 11.05 5.56 12 4zM8.57 6.42A15.7 15.7 0 007.47 11H4.07a8.03 8.03 0 014.5-4.58zM4.07 13h3.4c.28 1.64.8 3.17 1.5 4.58A8.03 8.03 0 014.07 13zm5.5 4.58c.7-1.41 1.22-2.94 1.5-4.58h4.86c.28 1.64.8 3.17 1.5 4.58A7.96 7.96 0 0112 20c-1.09 0-2.13-.22-3.07-.62zM15.43 17.58c.7-1.41 1.22-2.94 1.5-4.58h3.4a8.03 8.03 0 01-4.9 4.58z"/></svg>',
  },
  vpn: {
    name: 'VPN',
    svg: '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="#f472b6"><path d="M12 1C5.93 1 1 5.93 1 12s4.93 11 11 11 11-4.93 11-11S18.07 1 12 1zm0 2a9 9 0 019 9c0 1.74-.5 3.36-1.35 4.73l-1.42-1.42A7 7 0 0012 5a7 7 0 00-7.65 11.31l-1.42 1.42A9 9 0 0112 3zm-1 4v6l5 3 .9-1.45-4.1-2.45V7H11z"/></svg>',
  },
}

const UNKNOWN_SVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="#94a3b8"><path d="M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm1 15h-2v-2h2v2zm0-4h-2V7h2v6z"/></svg>`

async function fetchJson(url) {
  const res = await fetch(url, { headers: { 'User-Agent': 'speedtest-copy-icons' } })
  if (!res.ok) throw new Error(`HTTP ${res.status} for ${url}`)
  return res.json()
}

function existingSvgCount(dir) {
  if (!existsSync(dir)) return 0
  return readdirSync(dir).filter((f) => f.endsWith('.svg')).length
}

async function downloadFile(url, dest) {
  const res = await fetch(url, { headers: { 'User-Agent': 'speedtest-copy-icons' } })
  if (!res.ok) return false
  const buf = Buffer.from(await res.arrayBuffer())
  writeFileSync(dest, buf)
  return true
}

async function downloadBrowserIcon(dir) {
  const dest = join(browsersDest, `${dir}.svg`)
  const direct = `${BROWSER_RAW}/${dir}/${dir}.svg`
  if (await downloadFile(direct, dest)) return true

  try {
    const files = await fetchJson(
      `https://api.github.com/repos/alrra/browser-logos/contents/src/${encodeURIComponent(dir)}?ref=main`,
    )
    const svg = files.find((f) => f.type === 'file' && f.name.endsWith('.svg'))
    if (svg?.download_url) return await downloadFile(svg.download_url, dest)
  } catch {
    // no svg in this folder
  }
  return false
}

async function copyBrowsers() {
  mkdirSync(browsersDest, { recursive: true })
  const force = process.env.FORCE_ICONS === '1'
  const existing = existingSvgCount(browsersDest)

  if (!force && existing > 10) {
    console.log(`Using ${existing} cached browser icons (set FORCE_ICONS=1 to refresh)`)
  } else {
    let copied = 0
    try {
      const entries = await fetchJson(BROWSER_LOGOS_API)
      const dirs = entries.filter((e) => e.type === 'dir' && e.name !== 'archive').map((e) => e.name)
      for (const dir of dirs) {
        if (await downloadBrowserIcon(dir)) copied++
      }
      for (const [name, path] of EXTRA_BROWSERS) {
        const dest = join(browsersDest, `${name}.svg`)
        if (await downloadFile(`${BROWSER_RAW}/${path}`, dest)) copied++
      }
      console.log(`Downloaded ${copied} browser icons from GitHub`)
    } catch (err) {
      if (existing > 0) {
        console.warn(`Browser download skipped: ${err.message}`)
      } else {
        throw err
      }
    }
  }

  if (!existsSync(join(browsersDest, 'unknown.svg'))) {
    writeFileSync(join(browsersDest, 'unknown.svg'), UNKNOWN_SVG)
  }
  copySimpleIconBrowserSupplements()
  return existingSvgCount(browsersDest)
}

function copySimpleIconBrowserSupplements() {
  if (!existsSync(simpleIconsSrc)) return
  for (const [destName, srcName] of Object.entries(SIMPLE_ICON_BROWSER_SUPPLEMENT)) {
    const src = join(simpleIconsSrc, `${srcName}.svg`)
    const dest = join(browsersDest, `${destName}.svg`)
    if (existsSync(src) && !existsSync(dest)) {
      cpSync(src, dest)
    }
  }
}

function pickDeviconSvg(dir) {
  const files = readdirSync(dir)
  const original = files.find((f) => f.endsWith('-original.svg') && !f.includes('wordmark'))
  if (original) return join(dir, original)
  const plain = files.find((f) => f.endsWith('-plain.svg') && !f.includes('wordmark'))
  if (plain) return join(dir, plain)
  const svg = files.find((f) => f.endsWith('.svg') && !f.includes('wordmark'))
  return svg ? join(dir, svg) : null
}

function copyOs() {
  mkdirSync(osDest, { recursive: true })
  let copied = 0

  if (existsSync(deviconSrc)) {
    for (const name of DEVICON_OS) {
      const dir = join(deviconSrc, name)
      if (!existsSync(dir)) continue
      const src = pickDeviconSvg(dir)
      if (!src) continue
      cpSync(src, join(osDest, `${name}.svg`))
      copied++
    }
  }

  if (existsSync(simpleIconsSrc)) {
    for (const file of readdirSync(simpleIconsSrc)) {
      if (!file.endsWith('.svg')) continue
      const base = file.replace('.svg', '')
      if (!SIMPLE_ICONS_OS_RE.test(base)) continue
      const dest = join(osDest, file)
      if (existsSync(dest)) continue
      cpSync(join(simpleIconsSrc, file), dest)
      copied++
    }
  }

  writeFileSync(join(osDest, 'unknown.svg'), UNKNOWN_SVG)
  return copied + 1
}

function copyNetworkIcons() {
  mkdirSync(networksDest, { recursive: true })
  const meta = {}
  let copied = 0

  for (const [id, name] of Object.entries(CUSTOM_NETWORK_SVGS)) {
    writeFileSync(join(networksDest, `${id}.svg`), name.svg)
    meta[id] = { name: name.name, path: `/icons/networks/${id}.svg` }
    copied++
  }

  if (existsSync(simpleIconsSrc)) {
    for (const [slug, name] of Object.entries(NETWORK_SIMPLE_ICONS)) {
      const src = join(simpleIconsSrc, `${slug}.svg`)
      if (!existsSync(src)) continue
      const destName = slug
      cpSync(src, join(networksDest, `${destName}.svg`))
      if (!meta[destName]) {
        meta[destName] = { name, path: `/icons/networks/${destName}.svg` }
        copied++
      }
    }
  }

  if (existsSync(deviconSrc)) {
    for (const [slug, name] of Object.entries(NETWORK_DEVICON_ICONS)) {
      const dir = join(deviconSrc, slug)
      if (!existsSync(dir)) continue
      const src = pickDeviconSvg(dir)
      if (!src) continue
      const destName = `devicon-${slug}`
      if (existsSync(join(networksDest, `${destName}.svg`))) continue
      cpSync(src, join(networksDest, `${destName}.svg`))
      meta[destName] = { name, path: `/icons/networks/${destName}.svg` }
      copied++
    }
  }

  const icons = Object.entries(meta)
    .map(([id, item]) => ({ id, name: item.name, path: item.path }))
    .sort((a, b) => a.name.localeCompare(b.name, 'ru'))

  writeFileSync(
    networksManifest,
    `// Auto-generated by scripts/copy-icons.js — do not edit manually
export interface NetworkIconOption {
  id: string
  name: string
  path: string
}

export const NETWORK_ICONS: NetworkIconOption[] = ${JSON.stringify(icons, null, 2)}

export const NETWORK_ICON_COUNT = ${icons.length}
`,
  )

  return copied
}

function writeManifest(dest, exportName, codes, countName) {
  writeFileSync(
    dest,
    `// Auto-generated by scripts/copy-icons.js — do not edit manually
export const ${exportName} = ${JSON.stringify(codes, null, 2)} as const

export type ${exportName.replace('_CODES', 'Code')} = (typeof ${exportName})[number]

export const ${countName} = ${codes.length}
`,
  )
}

function generateManifests() {
  const browserCodes = readdirSync(browsersDest)
    .filter((f) => f.endsWith('.svg'))
    .map((f) => f.replace('.svg', ''))
    .sort()

  const osCodes = readdirSync(osDest)
    .filter((f) => f.endsWith('.svg'))
    .map((f) => f.replace('.svg', ''))
    .sort()

  writeManifest(browsersManifest, 'BROWSER_CODES', browserCodes, 'BROWSER_COUNT')
  writeManifest(osManifest, 'OS_CODES', osCodes, 'OS_COUNT')
  return { browserCodes: browserCodes.length, osCodes: osCodes.length }
}

async function main() {
  console.log('Preparing browser SVG icons…')
  const browserCount = await copyBrowsers()
  console.log(`Browser icons ready: ${browserCount} → public/icons/browsers`)

  console.log('Copying OS SVGs from devicon + simple-icons…')
  const osCount = copyOs()
  console.log(`OS icons ready: ${osCount} → public/icons/os`)

  console.log('Copying network preset icons…')
  const networkCount = copyNetworkIcons()
  console.log(`Network icons ready: ${networkCount} → public/icons/networks`)

  const { browserCodes, osCodes } = generateManifests()
  console.log(`Generated manifests: ${browserCodes} browsers, ${osCodes} OS`)
}

main().catch((err) => {
  console.error(err)
  process.exit(1)
})
