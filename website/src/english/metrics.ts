const gaId = import.meta.env.VITE_GA4_ID?.trim() || ''
const adsDestination = import.meta.env.VITE_ADS_SCAN_CONVERSION?.trim() || ''
const analytics = /^G-[A-Z0-9]+$/.test(gaId) ? gaId : ''
const ads = /^AW-\d+\/[\w-]+$/.test(adsDestination) ? adsDestination.split('/')[0] : ''
const choiceKey = 'foodlink_measurement'
export const metricsConfigured = !!(analytics || ads)
let enabled = false
let initialized = false
let memoryChoice: string | null = null

export function storedChoice() {
  try {
    return localStorage.getItem(choiceKey) ?? memoryChoice
  } catch {
    return memoryChoice
  }
}

export function subscribeChoice(notify: () => void) {
  window.addEventListener('foodlink-measurement', notify)
  window.addEventListener('storage', notify)
  return () => {
    window.removeEventListener('foodlink-measurement', notify)
    window.removeEventListener('storage', notify)
  }
}

const tag: (...items: unknown[]) => void = function () {
  const w = window as Window & { dataLayer?: unknown[] }
  w.dataLayer ??= []
  // eslint-disable-next-line prefer-rest-params -- gtag requires an Arguments object in the queue.
  w.dataLayer.push(arguments)
}

export function setMeasurement(agree: boolean) {
  memoryChoice = agree ? 'yes' : 'no'
  try {
    localStorage.setItem(choiceKey, memoryChoice)
  } catch { /* keep the choice in memory for this view */ }
  window.dispatchEvent(new Event('foodlink-measurement'))
}

export function applyMeasurement(agree: boolean) {
  if (agree === enabled) return
  enabled = agree && metricsConfigured
  if (!enabled && !initialized) return
  tag('consent', initialized ? 'update' : 'default', {
    analytics_storage: enabled && analytics ? 'granted' : 'denied',
    ad_storage: enabled && ads ? 'granted' : 'denied',
    ad_user_data: enabled && ads ? 'granted' : 'denied',
    ad_personalization: 'denied',
  })
  if (!enabled || initialized) return
  initialized = true
  tag('js', new Date())
  if (analytics) tag('config', analytics, { send_page_view: false, allow_google_signals: false })
  if (ads) tag('config', ads, { allow_ad_personalization_signals: false })
  const script = document.createElement('script')
  script.src = 'https://www.googletagmanager.com/gtag/js?id=' + (analytics || ads)
  script.async = true
  document.head.appendChild(script)
}

type EventName = 'page_view' | 'sample_open' | 'scan_start' | 'scan_complete' | 'scan_error' | 'email_click'
export function measure(event: EventName) {
  if (!enabled) return
  if (analytics) tag('event', event, { send_to: analytics })
  if (event === 'scan_complete' && ads) tag('event', 'conversion', { send_to: adsDestination })
}
