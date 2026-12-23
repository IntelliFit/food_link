import { useEffect } from 'react'
import { useLocation } from 'react-router-dom'
import { pageHead } from '@/content/head'

function upsertLink(rel: string, href: string) {
  let el = document.querySelector<HTMLLinkElement>(`link[rel="${rel}"]`)
  if (!el) {
    el = document.createElement('link')
    el.rel = rel
    document.head.appendChild(el)
  }
  el.href = href
}

function upsertScript(id: string, type: string, textContent: string) {
  let el = document.getElementById(id) as HTMLScriptElement | null
  if (!el) {
    el = document.createElement('script')
    el.id = id
    el.type = type
    document.head.appendChild(el)
  }
  el.type = type
  el.textContent = textContent
}

export function PageHead() {
  const { pathname } = useLocation()
  useEffect(() => {
    const head = pageHead(pathname)
    document.documentElement.lang = head.lang
    document.title = head.title
    for (const [key, value] of Object.entries(head.meta)) {
      const attr = key.startsWith('og:') ? 'property' : 'name'
      const selector = 'meta[' + attr + '="' + key + '"]'
      let meta = document.head.querySelector<HTMLMetaElement>(selector)
      if (!meta) {
        meta = document.createElement('meta')
        meta.setAttribute(attr, key)
        document.head.appendChild(meta)
      }
      meta.content = value
    }
    upsertLink('canonical', head.url)
    upsertLink('manifest', head.manifest)
    document.head.querySelectorAll('link[rel="alternate"][hreflang]').forEach(link => link.remove())
    for (const [lang, url] of Object.entries(head.alternates)) {
      const link = document.createElement('link')
      link.rel = 'alternate'
      link.hreflang = lang
      link.href = url
      document.head.appendChild(link)
    }
    Object.assign(window, { _globalHeadConfig: head.globalConfig })
    upsertScript('globalHeadConfig', 'text/javascript', 'window._globalHeadConfig = ' + JSON.stringify(head.globalConfig))
    upsertScript('structured-data', 'application/ld+json', JSON.stringify(head.globalConfig.structured))
  }, [pathname])
  return null
}
