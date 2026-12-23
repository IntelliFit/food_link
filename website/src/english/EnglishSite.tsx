import { useEffect, useRef, useState, useSyncExternalStore } from 'react'
import { Link, NavLink, useLocation } from 'react-router-dom'
import { ArrowUpRight, Check, ChevronDown, Globe, Menu, X } from 'lucide-react'
import { brand } from '@/content/brand'
import { Home, Gallery, FAQ } from './Home'
import { Product, About, Contact, Privacy } from './Information'
import { ScannerPage, MealDialog, type Selection } from './Scanner'
import { applyMeasurement, measure, metricsConfigured, setMeasurement, storedChoice, subscribeChoice } from './metrics'

const navigation = [
  ['/en', 'Home'], ['/en/product', 'Product'], ['/en/about', 'About'], ['/en/contact', 'Contact'],
]
function Logo() {
  return (
    <Link to="/en" className="fl-logo" aria-label="FoodLink home">
      <img src="/brand/foodlink.svg" alt="" width="38" height="38" />FoodLink
    </Link>
  )
}

function Header({ path }: { path: string }) {
  const [menu, setMenu] = useState<'language' | 'mobile' | null>(null)
  const header = useRef<HTMLElement>(null)
  const chinese = path === '/en/about' || path === '/en/privacy' ? path.slice(3) : '/'
  useEffect(() => {
    function outside(e: Event) {
      if (!header.current?.contains(e.target as Node)) setMenu(null)
    }
    function escape(e: KeyboardEvent) {
      if (e.key === 'Escape') setMenu(null)
    }
    document.addEventListener('pointerdown', outside)
    document.addEventListener('focusin', outside)
    document.addEventListener('keydown', escape)
    return () => {
      document.removeEventListener('pointerdown', outside)
      document.removeEventListener('focusin', outside)
      document.removeEventListener('keydown', escape)
    }
  }, [])

  return (
    <header className="fl-header" ref={header} onClick={e => { if ((e.target as Element).closest('a')) setMenu(null) }}>
      <div className="fl-wrap fl-bar">
        <Logo />
        <nav aria-label="Main navigation" id="fl-nav" className={menu === 'mobile' ? 'open' : ''}>
          {navigation.map(([href, title]) => <NavLink key={href} end to={href}>{title}</NavLink>)}
          <a className="fl-mobile-only" href={chinese} lang="zh-CN" hrefLang="zh-CN">简体中文</a>
        </nav>
        <div className="fl-tools">
          <div className="fl-language">
            <button aria-expanded={menu === 'language'} aria-label="Change language" onClick={() => setMenu(menu === 'language' ? null : 'language')}>
              <Globe size={17} /> EN <ChevronDown size={14} />
            </button>
            {menu === 'language' && <div>
              <button onClick={() => setMenu(null)}>English <Check size={15} /></button>
              <a href={chinese} lang="zh-CN" hrefLang="zh-CN">简体中文</a>
            </div>}
          </div>
          <Link className="fl-btn fl-small" to="/en/calorie-scanner">Try for free <ArrowUpRight /></Link>
          <button className="fl-mobile-only" aria-label="Menu" aria-expanded={menu === 'mobile'} aria-controls="fl-nav"
            onClick={() => setMenu(menu === 'mobile' ? null : 'mobile')}>{menu === 'mobile' ? <X /> : <Menu />}</button>
        </div>
      </div>
    </header>
  )
}

function Footer({ settings }: { settings: () => void }) {
  return (
    <footer className="fl-footer"><div className="fl-wrap">
      <div className="fl-section-line">
        <Logo />
        <nav aria-label="Footer">
          <Link to="/en/calorie-scanner">Calorie scanner</Link>
          <Link to="/en/about">About</Link>
          <Link to="/en/contact">Contact</Link>
          <Link to="/en/privacy">Privacy</Link>
          {metricsConfigured && <button onClick={settings}>Cookie settings</button>}
          <a href="/" hrefLang="zh-CN" lang="zh-CN">中文</a>
        </nav>
      </div>
      <div className="fl-legal">
        <span>© 2026 FoodLink · <a lang="zh-CN" href={brand.icpUrl} target="_blank" rel="noopener">{brand.icpNumber}</a></span>
        <span>Nutrition estimates are for general information only.</span>
      </div>
    </div></footer>
  )
}

function Consent({ choose }: { choose: (agree: boolean) => void }) {
  return (
    <aside className="fl-cookie" aria-label="Cookie preferences">
      <p>Allow Google Analytics and Ads to measure visits and completed scans? Meal photos and nutrition results are excluded. <Link to="/en/privacy">Privacy</Link></p>
      <div className="fl-actions">
        <button className="fl-btn fl-small fl-outline" onClick={() => choose(false)}>Decline</button>
        <button className="fl-btn fl-small" onClick={() => choose(true)}>Allow</button>
      </div>
    </aside>
  )
}

function Page({ path }: { path: string }) {
  const [selected, setSelected] = useState<{ id: number; value: Selection } | null>(null)
  function select(value: Selection) {
    if ('meal' in value) measure('sample_open')
    setSelected(last => ({ id: (last?.id ?? 0) + 1, value }))
  }
  return (
    <>
      <Header path={path} />
      <main id="main">
        {path === '/en' ? <Home select={select} /> :
         path === '/en/product' ? <Product select={select} /> :
         path === '/en/about' ? <About /> :
         path === '/en/contact' ? <Contact /> :
         path === '/en/privacy' ? <Privacy /> :
         path === '/en/calorie-scanner' ? <ScannerPage select={select} /> :
         <div className="fl-intro fl-tool"><h1>Page not found.</h1><Link className="fl-text" to="/en">Back to FoodLink</Link></div>}
        {(path === '/en' || path === '/en/calorie-scanner') && <Gallery select={select} />}
        {(path === '/en' || path === '/en/product') && <FAQ />}
      </main>
      {selected && <MealDialog key={selected.id} selection={selected.value} select={select} close={() => setSelected(null)} />}
    </>
  )
}

export default function EnglishSite() {
  const path = useLocation().pathname.replace(/\/+$/, '')
  const [showChoice, setShowChoice] = useState(false)
  const choice = useSyncExternalStore(subscribeChoice, metricsConfigured ? storedChoice : () => 'off', () => 'off')
  const lastPage = useRef('')
  useEffect(() => {
    window.scrollTo({ top: 0, behavior: 'instant' })
  }, [path])

  useEffect(() => {
    applyMeasurement(choice === 'yes')
    if (choice !== 'yes' || path === lastPage.current) return
    lastPage.current = path
    measure('page_view')
  }, [path, choice])

  function choose(agree: boolean) {
    setMeasurement(agree)
    setShowChoice(false)
  }

  return (
    <div className="fl">
      <a className="fl-skip" href="#main">Skip to content</a>
      <Page path={path} key={path} />
      <Footer settings={() => setShowChoice(true)} />
      {(showChoice || choice === null) && <Consent choose={choose} />}
    </div>
  )
}
