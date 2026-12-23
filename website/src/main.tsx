import { StrictMode } from 'react'
import { createRoot, hydrateRoot } from 'react-dom/client'
import { BrowserRouter } from 'react-router-dom'
import { PageHead } from './components/seo/PageHead'
import './index.css'
import './english/site.css'

// Language links use full document navigation. English visitors skip the Chinese
// app, developer console and 3D phone modules.
const english = /^\/en(?:\/|$)/.test(location.pathname)
const entry = english ? import('./english/EnglishSite') : import('./App')
entry.then(({ default: Site }) => {
  const root = document.getElementById('root')!
  const view = <StrictMode><BrowserRouter><PageHead /><Site /></BrowserRouter></StrictMode>
  if (english && root.hasChildNodes()) hydrateRoot(root, view)
  else createRoot(root).render(view)
})
