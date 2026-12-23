// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from 'vitest'
import { pageHead, pageSeoByPath, renderEnglish } from './prerender'
import { salmon, totals } from './meals'
import { analyzePhoto } from './scan'

const paths = ['/en', '/en/product', '/en/about', '/en/contact', '/en/calorie-scanner', '/en/privacy']

describe('English search and static pages', () => {
  it.each(paths)('renders %s with its own canonical, language and body', path => {
    const head = pageHead(path + '/')
    expect(head.lang).toBe('en')
    expect(head.url).toBe(pageHead('/').url + path)
    expect(head.title).toContain('FoodLink')
    expect(head.meta['og:locale']).toBe('en_US')
    expect(head.globalConfig.structured).toMatchObject({ inLanguage: 'en', url: head.url })
    const doc = new DOMParser().parseFromString(renderEnglish(path), 'text/html')
    expect(doc.querySelectorAll('h1')).toHaveLength(1)
    for (const link of doc.querySelectorAll('a[href^="/en"]')) {
      expect(Object.hasOwn(pageSeoByPath, link.getAttribute('href')!)).toBe(true)
    }
    if (path === '/en/contact') expect(doc.querySelector('a[href^="mailto:"]')).toBeTruthy()
  })
  it('keeps Chinese metadata, reciprocal links, and private routes out of the index', () => {
    expect(pageHead('/about').alternates).toEqual(pageHead('/en/about').alternates)
    expect(pageHead('/').lang).toBe('zh-CN')
    expect(pageHead('/developer/docs').alternates).toEqual({})
    for (const path of ['/developer/console', '/share/food-record/abc', '/en/missing']) {
      expect(pageHead(path).meta.robots).toContain('noindex')
    }
  })
})

afterEach(() => {
  vi.unstubAllGlobals()
  vi.unstubAllEnvs()
  localStorage.clear()
})

describe('guest scanner', () => {
  it('scales all four totals together', () => {
    expect(totals(salmon.items, 0.5)).toEqual({ calories: 292, protein: 19, carbs: 25, fat: 13 })
  })
  it('uses one guest ID, no account credentials and no invented values for missing data', async () => {
    const response = { code: 0, data: { items: [
      { name: '米饭', nutrients: { calories: 130, carbs: 28, protein: 3, fat: 0 } },
      { name: 'Egg', nutrients: { calories: 70, carbs: 1, protein: 6, fat: 0 }, missing_nutrients: ['fat'] },
    ] } }
    const fetchMock = vi.fn<(url: string, options: RequestInit) => Promise<Response>>()
      .mockResolvedValueOnce(Response.json(response)).mockResolvedValueOnce(Response.json(response))
    vi.stubGlobal('fetch', fetchMock)
    const signal = new AbortController().signal
    const foods = await analyzePhoto('photo', signal)
    await analyzePhoto('another', signal)
    const requests = fetchMock.mock.calls.map(([, options]) => JSON.parse(String(options.body)))
    expect(requests[0].anon_id).toMatch(/^web_[a-z0-9-]+$/)
    expect(requests[1].anon_id).toBe(requests[0].anon_id)
    expect(fetchMock.mock.calls[0][0]).toMatch(/\/api\/onboarding\/try$/)
    expect(fetchMock.mock.calls[0][1]).toMatchObject({ credentials: 'omit', signal, method: 'POST' })
    expect(foods[0].name).toBe('Rice')
    expect(totals(foods)).toEqual({ calories: 200, carbs: 29, protein: 9, fat: null })
  })
  it.each([[10029, 'later'], [10030, 'tomorrow'], [10031, 'later'], [0, 'detected']] as const)(
    'does not display an example in place of an unsuccessful scan (%s)', async (code, message) => {
      vi.stubGlobal('fetch', async () => Response.json({ code, data: { items: [] } }, { status: code ? 429 : 200 }))
      await expect(analyzePhoto('photo', new AbortController().signal)).rejects.toThrow(message)
    })
})

it('does not load tags without consent and only counts completed real scans as ad conversions', async () => {
  vi.stubEnv('VITE_GA4_ID', 'G-EXAMPLE')
  vi.stubEnv('VITE_ADS_SCAN_CONVERSION', 'AW-12345/example')
  vi.resetModules()
  const { measure, applyMeasurement } = await import('./metrics')
  measure('scan_complete')
  expect(document.querySelector('script[src*="googletagmanager"]')).toBeNull()
  applyMeasurement(true)
  measure('sample_open')
  measure('scan_error')
  measure('scan_complete')
  applyMeasurement(false)
  measure('scan_complete')
  const events = (window as Window & { dataLayer?: ArrayLike<unknown>[] }).dataLayer!.map(row => Array.from(row))
  expect(events.filter(row => row[1] === 'conversion')).toEqual([['event', 'conversion', { send_to: 'AW-12345/example' }]])
})
