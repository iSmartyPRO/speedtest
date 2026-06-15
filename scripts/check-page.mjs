import { chromium } from 'playwright-core'

const url = process.env.URL || 'https://speedtest.ismarty.pro/'
const browser = await chromium.launch({ args: ['--no-sandbox'] })
const page = await browser.newPage()
const errors = []
const failed = []

page.on('pageerror', (e) => errors.push(`pageerror: ${e.message}`))
page.on('console', (m) => {
  if (m.type() === 'error') errors.push(`console: ${m.text()}`)
})
page.on('requestfailed', (r) => failed.push(`${r.failure()?.errorText || 'fail'} ${r.url()}`))

await page.goto(url, { waitUntil: 'networkidle', timeout: 30000 })
await page.waitForTimeout(3000)

const html = await page.locator('#app').innerHTML()
const text = await page.locator('body').innerText()

console.log('URL', url)
console.log('APP_HTML_LEN', html.length)
console.log('BODY_TEXT', JSON.stringify(text.slice(0, 500)))
console.log('FAILED_REQUESTS', JSON.stringify(failed))
console.log('ERRORS', JSON.stringify(errors))

await browser.close()
