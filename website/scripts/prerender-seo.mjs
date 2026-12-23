import fs from 'node:fs/promises'
import { createHash } from 'node:crypto'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { zipSync } from 'fflate'
import { runnerImport } from 'vite'

const __dirname = path.dirname(fileURLToPath(import.meta.url))
const root = path.resolve(__dirname, '..')
const distDir = path.resolve(root, process.env.FOODLINK_SITE_DIST || 'dist')
const indexHtmlPath = path.join(distDir, 'index.html')
const today = new Date().toISOString().slice(0, 10)
const { module: pages } = await runnerImport('./src/english/prerender.ts', {
  root, configFile: false, mode: 'production', resolve: { alias: { '@': path.resolve(root, 'src') } },
})
const { SITE_URL: siteUrl, pageSeoByPath, pageHead, renderEnglish } = pages
const routeConfigs = Object.values(pageSeoByPath)

function scriptJson(value) {
  return JSON.stringify(value).replace(/</g, '\\u003C')
}

function escapeHtml(value) {
  return value
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
}

function escapeAttr(value) {
  return escapeHtml(value).replaceAll('"', '&quot;')
}

function replaceTag(html, pattern, replacement, label) {
  if (!pattern.test(html)) throw new Error('Missing ' + label + ' in dist/index.html')
  return html.replace(pattern, () => replacement)
}

function injectSeo(html, route) {
  const head = pageHead(route.path)
  const english = head.lang === 'en'
  let output = html.replace('<html lang="zh-CN">', '<html lang="' + head.lang + '">')
  output = replaceTag(output, /<title>[\s\S]*?<\/title>/i, '<title>' + escapeHtml(head.title) + '</title>', 'title')
  for (const [key, value] of Object.entries(head.meta)) {
    const attr = key.startsWith('og:') ? 'property' : 'name'
    const tag = '<meta ' + attr + '="' + key + '" content="' + escapeAttr(value) + '" />'
    const pattern = new RegExp('<meta\\s+' + attr + '="' + key + '"\\s+content="[^"]*"\\s*/?>', 'i')
    output = replaceTag(output, pattern, tag, key)
  }
  const links = ['<link rel="canonical" href="' + escapeAttr(head.url) + '" />']
  for (const [lang, href] of Object.entries(head.alternates)) {
    links.push('<link rel="alternate" hreflang="' + lang + '" href="' + escapeAttr(href) + '" />')
  }
  output = replaceTag(output, /<link\s+rel="canonical"\s+href="[^"]*"\s*\/?>/i, links.join('\n    '), 'canonical')
  output = replaceTag(output, /<script\s+type="text\/javascript"\s+id="globalHeadConfig">[\s\S]*?<\/script>/i,
    '<script type="text/javascript" id="globalHeadConfig">window._globalHeadConfig = ' + scriptJson(head.globalConfig) + '</script>', 'globalHeadConfig')
  output = replaceTag(output, /<script\s+type="application\/ld\+json"\s+id="structured-data">[\s\S]*?<\/script>/i,
    '<script type="application/ld+json" id="structured-data">' + scriptJson(head.globalConfig.structured) + '</script>', 'structured-data')
  if (english) {
    output = output.replace('href="/site.webmanifest"', 'href="' + head.manifest + '"')
      .replace(/<noscript>[\s\S]*?<\/noscript>/i, '<noscript><p style="margin:1em;text-align:center">Enable JavaScript for photo analysis and interactive examples. <a href="/en/product">How it works</a></p></noscript>')
      .replaceAll('type="image/png" href="/brand/login-logo.png"', 'type="image/svg+xml" href="/brand/foodlink.svg"')
    const body = renderEnglish(route.path)
    output = replaceTag(output, /<div id="root"><\/div>/, '<div id="root">' + body + '</div>', 'root')
  }
  return output
}

function buildSitemap(routes) {
  const body = routes
    .filter(route => route.index !== false)
    .map(route => {
      const head = pageHead(route.path)
      const links = Object.entries(head.alternates).map(([lang, href]) =>
        '    <xhtml:link rel="alternate" hreflang="' + lang + '" href="' + escapeAttr(href) + '" />')
      return [
        '  <url>',
        '    <loc>' + escapeHtml(route.path === '/' ? siteUrl + '/' : head.url) + '</loc>',
        ...links, '    <lastmod>' + today + '</lastmod>', '  </url>',
      ].join('\n')
    }).join('\n')
  return '<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:xhtml="http://www.w3.org/1999/xhtml">\n' + body + '\n</urlset>\n'
}

const baseHtml = await fs.readFile(indexHtmlPath, 'utf8')

for (const route of routeConfigs) {
  const renderedHtml = injectSeo(baseHtml, route)
  const targetPath = route.path === '/'
    ? indexHtmlPath
    : path.join(distDir, route.path.replace(/^\/+/, ''), 'index.html')
  await fs.mkdir(path.dirname(targetPath), { recursive: true })
  await fs.writeFile(targetPath, renderedHtml, 'utf8')
}

await fs.writeFile(path.join(distDir, 'sitemap.xml'), buildSitemap(routeConfigs), 'utf8')

const openApiSource = path.resolve(__dirname, '..', '..', 'docs', 'openapi', 'foodlink-openapi-v1.yaml')
const openApiTarget = path.join(distDir, 'openapi', 'foodlink-openapi-v1.yaml')
await fs.mkdir(path.dirname(openApiTarget), { recursive: true })
await fs.copyFile(openApiSource, openApiTarget)

const aiGuideSource = path.resolve(__dirname, '..', '..', 'docs', 'ai', 'foodlink-ai-integration.md')
const aiGuideTarget = path.join(distDir, 'developer', 'ai-guide.md')
await fs.mkdir(path.dirname(aiGuideTarget), { recursive: true })
await fs.copyFile(aiGuideSource, aiGuideTarget)

const llmsSource = path.resolve(__dirname, '..', '..', 'docs', 'ai', 'llms.txt')
await fs.copyFile(llmsSource, path.join(distDir, 'llms.txt'))

const mcpReadmeSource = path.resolve(__dirname, '..', '..', 'integrations', 'foodlink-mcp', 'README.md')
await fs.copyFile(mcpReadmeSource, path.join(distDir, 'developer', 'mcp-readme.md'))

const mcpRoot = path.resolve(__dirname, '..', '..', 'integrations', 'foodlink-mcp')
const mcpPackage = JSON.parse(await fs.readFile(path.join(mcpRoot, 'package.json'), 'utf8'))
const mcpBundleFiles = [
  'README.md',
  'package.json',
  'src/client.mjs',
  'src/server.mjs',
  'examples/codex-config.toml',
  'examples/mcp-config.json',
  'examples/test-api.ps1',
  'test/client.test.mjs',
  'test/server.test.mjs',
]
const deterministicMtime = new Date('2020-01-01T00:00:00.000Z')
const mcpZipEntries = {}
for (const relativePath of mcpBundleFiles) {
  mcpZipEntries[`foodlink-mcp/${relativePath}`] = [
    await fs.readFile(path.join(mcpRoot, relativePath)),
    { mtime: deterministicMtime },
  ]
}

const mcpZip = zipSync(mcpZipEntries, { level: 9 })
const mcpSha256 = createHash('sha256').update(mcpZip).digest('hex')
const mcpFileName = `foodlink-mcp-v${mcpPackage.version}.zip`
const downloadsDir = path.join(distDir, 'downloads')
await fs.mkdir(downloadsDir, { recursive: true })
await fs.writeFile(path.join(downloadsDir, mcpFileName), mcpZip)
await fs.writeFile(path.join(downloadsDir, 'foodlink-mcp-latest.zip'), mcpZip)
await fs.writeFile(path.join(downloadsDir, `${mcpFileName}.sha256`), `${mcpSha256}  ${mcpFileName}\n`, 'utf8')
await fs.writeFile(path.join(downloadsDir, 'foodlink-mcp-latest.zip.sha256'), `${mcpSha256}  foodlink-mcp-latest.zip\n`, 'utf8')
await fs.writeFile(path.join(downloadsDir, 'foodlink-mcp-manifest.json'), `${JSON.stringify({
  name: mcpPackage.name,
  version: mcpPackage.version,
  format: 'zip',
  file: mcpFileName,
  url: `${siteUrl}/downloads/${mcpFileName}`,
  latest_url: `${siteUrl}/downloads/foodlink-mcp-latest.zip`,
  sha256: mcpSha256,
  bytes: mcpZip.byteLength,
  node: mcpPackage.engines?.node || '>=20',
  api_base_url: 'https://api.healthymax.cn/open/v1',
  docs_url: `${siteUrl}/developer/mcp-readme.md`,
}, null, 2)}\n`, 'utf8')
