import { absoluteUrl, resolvePageSeo, siteSeo } from './seo'

function buildStructuredData(pathname: string) {
  const page = resolvePageSeo(pathname)
  const pageUrl = absoluteUrl(page.path)

  if (page.path.startsWith('/en')) {
    const type = page.path === '/en/contact' ? 'ContactPage' : page.path === '/en/about' ? 'AboutPage' : 'WebPage'
    return {
      '@context': 'https://schema.org', '@type': type,
      url: pageUrl, name: page.title, description: page.description, image: page.image, inLanguage: 'en',
      isPartOf: { '@type': 'WebSite', name: 'FoodLink', url: absoluteUrl('/en') },
      publisher: { '@type': 'Organization', name: siteSeo.author, alternateName: 'FoodLink', url: absoluteUrl('/') },
      ...(['/en', '/en/product', '/en/calorie-scanner'].includes(page.path) && {
        mainEntity: {
          '@type': 'WebApplication', name: 'FoodLink AI Food Scanner', applicationCategory: 'HealthApplication',
          operatingSystem: 'Web', url: absoluteUrl('/en/calorie-scanner'), inLanguage: 'en',
          description: resolvePageSeo('/en/calorie-scanner').description,
        },
      }),
    }
  }

  if (page.path === '/') {
    return {
      '@context': 'https://schema.org',
      '@graph': [
        {
          '@type': 'WebSite',
          url: absoluteUrl('/'),
          name: siteSeo.siteName,
          alternateName: siteSeo.fullName,
          description: siteSeo.defaultDescription,
          inLanguage: 'zh-CN',
          publisher: {
            '@id': `${absoluteUrl('/')}#organization`,
          },
        },
        {
          '@type': 'Organization',
          '@id': `${absoluteUrl('/')}#organization`,
          name: siteSeo.author,
          alternateName: siteSeo.fullName,
          url: absoluteUrl('/'),
          logo: {
            '@type': 'ImageObject',
            url: siteSeo.ogImage,
          },
          image: siteSeo.ogImage,
        },
        {
          '@type': 'SoftwareApplication',
          name: siteSeo.fullName,
          applicationCategory: 'HealthApplication',
          operatingSystem: 'WeChat Mini Program',
          offers: {
            '@type': 'Offer',
            price: '0',
            priceCurrency: 'CNY',
          },
          description: siteSeo.defaultDescription,
          url: pageUrl,
          image: siteSeo.ogImage,
        },
      ],
    }
  }

  return {
    '@context': 'https://schema.org',
    '@type': 'WebPage',
    url: pageUrl,
    name: page.title,
    description: page.description,
    image: page.image ?? siteSeo.ogImage,
    inLanguage: 'zh-CN',
    isPartOf: {
      '@type': 'WebSite',
      url: absoluteUrl('/'),
      name: siteSeo.siteName,
    },
  }
}

export function pageHead(pathname: string) {
  const page = resolvePageSeo(pathname)
  const url = absoluteUrl(page.path)
  const en = /^\/en(?:\/|$)/.test(page.path)
  const name = en ? 'FoodLink' : siteSeo.siteName
  const image = page.image ?? siteSeo.ogImage
  const keywords = page.keywords ?? siteSeo.keywords
  const structured = buildStructuredData(page.path)
  // Only actual counterparts get language alternates.
  const zh = en ? page.path.slice(3) || '/' : page.path
  const alternates = ['/', '/about', '/privacy'].includes(zh) ? {
    'zh-CN': absoluteUrl(zh),
    en: absoluteUrl(zh === '/' ? '/en' : '/en' + zh),
    'x-default': absoluteUrl(zh),
  } : {}
  return {
    url, title: page.title, lang: en ? 'en' : 'zh-CN',
    manifest: en ? '/en.webmanifest' : '/site.webmanifest',
    alternates,
    meta: {
      description: page.description, keywords, author: siteSeo.author,
      'application-name': name, 'apple-mobile-web-app-title': name,
      robots: page.index === false ? 'noindex, nofollow' : 'index, follow',
      'og:title': page.title, 'og:description': page.description, 'og:url': url,
      'og:type': page.ogType ?? 'website', 'og:site_name': name,
      'og:locale': en ? 'en_US' : 'zh_CN', 'og:image': image,
      'og:image:alt': page.imageAlt ?? siteSeo.ogImageAlt,
      'twitter:card': 'summary_large_image', 'twitter:title': page.title,
      'twitter:description': page.description, 'twitter:image': image,
      'twitter:site': siteSeo.twitterSite, 'twitter:url': url,
      'theme-color': en ? '#fafbf6' : siteSeo.themeColor,
    },
    globalConfig: {
      site_name: name, site_url: absoluteUrl('/'), title: page.title, author: siteSeo.author,
      description: page.description, keywords,
      og: { url, site_name: name, title: page.title, description: page.description, cover_image: image },
      structured,
    },
  }
}
