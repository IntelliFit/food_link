import { createElement } from 'react'
import { renderToString } from 'react-dom/server'
import { StaticRouter } from 'react-router-dom'
import EnglishSite from './EnglishSite'

export { pageHead } from '../content/head'
export { pageSeoByPath, SITE_URL } from '../content/seo'

export function renderEnglish(path: string) {
  return renderToString(createElement(StaticRouter, { location: path }, createElement(EnglishSite)))
}
