import { brand } from '@/content/brand'

/** 官网 canonical 根域名，部署后可通过 Vite 环境变量覆盖 */
export const SITE_URL = (import.meta.env.VITE_SITE_URL || 'https://healthymax.cn').replace(/\/+$/, '')
export const DEFAULT_OG_IMAGE_PATH = '/images/shouye.jpg'

export const siteSeo = {
  siteName: brand.shortName,
  fullName: brand.fullName,
  author: brand.companyName,
  defaultTitle: `${brand.shortName}丨${brand.slogan}`,
  defaultDescription: `${brand.fullName}（${brand.legalName}）— ${brand.subSlogan}。AI 智能饮食记录、热量分析与营养洞察，微信小程序即刻体验。`,
  keywords: [
    brand.shortName,
    brand.fullName,
    brand.legalName,
    '饮食记录',
    '热量计算',
    '营养分析',
    'AI 健康管理',
    '微信小程序',
    '减脂',
    '健康饮食',
  ].join(','),
  themeColor: '#00bc7d',
  ogImage: `${SITE_URL.replace(/\/$/, '')}${DEFAULT_OG_IMAGE_PATH}`,
  ogImageAlt: '食探官网首页饮食分析与记录界面预览',
  twitterSite: '@healthymax',
} as const

export type PageSeoConfig = {
  title: string
  description: string
  path: string
  /** 是否允许索引，默认 true */
  index?: boolean
  ogType?: 'website' | 'article'
  keywords?: string
  image?: string
  imageAlt?: string
}

function englishPage(path: string, title: string, description: string): PageSeoConfig {
  return {
    path, title, description,
    keywords: 'FoodLink, AI food scanner, photo calorie calculator, macro breakdown',
    image: SITE_URL + '/images/meals/salmon-1060.webp',
    imageAlt: 'Grilled salmon, avocado and rice bowl',
  }
}

export const pageSeoByPath: Record<string, PageSeoConfig> = {
  '/en': englishPage('/en', 'FoodLink | AI Food Scanner & Photo Calorie Calculator',
    'Turn one meal photo into an estimate of calories, protein, carbs and fat. Try the FoodLink scanner in your browser or explore interactive sample meals.'),
  '/en/product': englishPage('/en/product', 'How the AI Food Scanner Works | FoodLink',
    'Learn how FoodLink recognizes foods, estimates portions and shows a nutrition breakdown for each ingredient. Adjust the serving size to fit your meal.'),
  '/en/about': englishPage('/en/about', 'About FoodLink | Our Food & Nutrition Tools',
    'Meet the Beijing team behind FoodLink and learn why we built a photo scanner for everyday meals.'),
  '/en/contact': englishPage('/en/contact', 'Contact FoodLink | Support & Partnerships',
    'Reach the FoodLink team by email for scanner support, product feedback and partnership inquiries.'),
  '/en/calorie-scanner': englishPage('/en/calorie-scanner', 'Free AI Calorie Scanner from a Photo | FoodLink',
    'Upload a JPG, PNG or WebP meal photo and review your estimated calories and macros. Try a free guest scan without an account.'),
  '/en/privacy': englishPage('/en/privacy', 'Web Scanner Privacy | FoodLink',
    'Read how FoodLink handles meal photos, guest scan limits and optional measurement, and how to contact us about your data.'),
  '/': {
    title: siteSeo.defaultTitle,
    description: siteSeo.defaultDescription,
    path: '/',
    ogType: 'website',
    image: siteSeo.ogImage,
    imageAlt: siteSeo.ogImageAlt,
  },
  '/about': {
    title: `关于我们丨${brand.fullName}`,
    description: `了解${brand.fullName}：AI 驱动的饮食健康管理小程序，帮助用户拍照识热量、记录饮食与运动。由${brand.companyName}提供产品与技术支持。`,
    path: '/about',
    keywords: `${brand.shortName},${brand.fullName},${brand.legalName},关于我们,AI 饮食健康管理`,
    image: siteSeo.ogImage,
    imageAlt: siteSeo.ogImageAlt,
  },
  '/blog': {
    title: `博客丨${brand.fullName}`,
    description: `${brand.fullName}官方博客，分享健康饮食、营养科学与产品更新。`,
    path: '/blog',
    keywords: `${brand.shortName},${brand.fullName},健康饮食博客,营养知识,产品更新`,
    index: false,
    image: siteSeo.ogImage,
    imageAlt: siteSeo.ogImageAlt,
  },
  '/agreement': {
    title: `用户协议丨${brand.fullName}`,
    description: `${brand.fullName}用户服务协议与使用条款。`,
    path: '/agreement',
    keywords: `${brand.shortName},${brand.fullName},用户协议,服务条款`,
    image: siteSeo.ogImage,
    imageAlt: siteSeo.ogImageAlt,
  },
  '/privacy': {
    title: `隐私政策丨${brand.fullName}`,
    description: `${brand.fullName}隐私政策，说明我们如何收集、使用与保护您的个人信息。`,
    path: '/privacy',
    keywords: `${brand.shortName},${brand.fullName},隐私政策,个人信息保护`,
    image: siteSeo.ogImage,
    imageAlt: siteSeo.ogImageAlt,
  },
  '/developer': {
    title: `食探开放平台丨API 与 MCP`,
    description: `通过食探开放平台 API 与 MCP，为 Agent、应用和硬件接入食物识别与可信营养数据。`,
    path: '/developer',
    keywords: `${brand.shortName},食物识别API,营养API,MCP,AI Agent,硬件接入`,
    image: siteSeo.ogImage,
    imageAlt: siteSeo.ogImageAlt,
  },
  '/developer/docs': {
    title: `食探开放平台开发文档丨API 参数与 MCP`,
    description: `食探开放平台完整开发文档：图片上传、普通与精准食物识别、文字分析、营养搜索、异步任务、计费和 MCP 接入。`,
    path: '/developer/docs',
    keywords: `${brand.shortName},食物识别API文档,营养API参数,MCP文档,图片识别API,AI Agent`,
    image: siteSeo.ogImage,
    imageAlt: siteSeo.ogImageAlt,
  },
  '/developer/console': {
    title: `开发者控制台丨${brand.fullName}`,
    description: `管理食探开放平台应用、API Key、点数和充值订单。`,
    path: '/developer/console',
    index: false,
    image: siteSeo.ogImage,
    imageAlt: siteSeo.ogImageAlt,
  },
}

const sharePageSeo: PageSeoConfig = {
  title: `饮食记录分享丨${brand.fullName}`,
  description: `${brand.fullName}饮食记录分享页，可查看餐次热量、营养结构与食物明细。`,
  path: '/share/food-record',
  index: false,
  ogType: 'website',
  keywords: `${brand.shortName},${brand.fullName},饮食记录分享,热量分析,营养结构`,
  image: siteSeo.ogImage,
  imageAlt: siteSeo.ogImageAlt,
}

/** 构建 sitemap 用的公开路由 */
export const publicRoutes = Object.values(pageSeoByPath)
  .filter((page) => page.index !== false)
  .map((page) => page.path)

function normalizePathname(pathname: string): string {
  if (!pathname) return '/'
  const withoutQuery = pathname.split(/[?#]/, 1)[0] || '/'
  if (withoutQuery === '/') return '/'
  return withoutQuery.replace(/\/+$/, '') || '/'
}

export function resolvePageSeo(pathname: string): PageSeoConfig {
  const normalizedPath = normalizePathname(pathname)
  if (normalizedPath.startsWith('/share/food-record/')) {
    return { ...sharePageSeo, path: normalizedPath }
  }
  if (normalizedPath.startsWith('/en/') && !pageSeoByPath[normalizedPath]) {
    return { ...pageSeoByPath['/en'], path: normalizedPath, index: false, title: 'Page not found | FoodLink' }
  }
  return pageSeoByPath[normalizedPath] ?? pageSeoByPath['/']
}

export function absoluteUrl(path: string): string {
  if (path.startsWith('http')) return path
  const baseUrl = SITE_URL.replace(/\/$/, '')
  if (!path || path === '/') return baseUrl
  const normalized = path.startsWith('/') ? path : `/${path}`
  return `${baseUrl}${normalized}`
}
