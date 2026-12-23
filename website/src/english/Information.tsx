import { useState } from 'react'
import { Link } from 'react-router-dom'
import { ArrowRight, ArrowUpRight, Check, Copy, Mail } from 'lucide-react'
import { brand } from '@/content/brand'
import { samples } from './meals'
import { measure } from './metrics'
import type { SelectMeal } from './Scanner'

export function Product({ select }: { select: SelectMeal }) {
  return (
    <section className="fl-wrap fl-split">
      <div>
        <span className="fl-kicker">FoodLink calorie scanner</span>
        <h1>One photo.<br /><em>A closer look.</em></h1>
        <p>See how each ingredient contributes to your meal, from the noodles to the eggs on top.</p>
        <ol className="fl-steps">
          <li><b>Take a photo</b><p>Fit the full plate in the frame and check the preview before sending.</p></li>
          <li><b>Review the breakdown</b><p>Open each food to see estimated calories, protein, carbohydrates and fat.</p></li>
          <li><b>Adjust your portion</b><p>Sharing a dish? Select half a serving to recalculate the whole meal.</p></li>
        </ol>
        <Link className="fl-btn" to="/en/calorie-scanner">Try the scanner <ArrowRight /></Link>
      </div>
      <button className="fl-feature" onClick={() => select({ meal: samples[1] })}>
        <img src={samples[1].image} alt="Tomato and scrambled egg noodles" />
        <span>Explore this sample <ArrowUpRight /></span>
      </button>
    </section>
  )
}

export function About() {
  return (
    <section className="fl-wrap fl-split">
      <div>
        <span className="fl-kicker">About FoodLink</span>
        <h1>Real food.<br /><em>Less guesswork.</em></h1>
        <p>A bowl of noodles rarely comes with a nutrition label. We built FoodLink to help people understand the everyday meals they actually eat.</p>
        <p>Our team in Beijing develops 食探, a food and activity tracker available on WeChat. The English web scanner brings its photo analysis to anyone with a browser.</p>
        <p>FoodLink is developed and supported by <span lang="zh-CN">{brand.companyName}</span>.</p>
        <Link className="fl-btn" to="/en/product">Explore the product <ArrowRight /></Link>
      </div>
      <img className="fl-feature" src={samples[0].image} alt="Fresh greens, sliced chicken, steak and quinoa in a bowl" />
    </section>
  )
}

export function Contact() {
  const [message, setMessage] = useState('')
  const email = brand.contact.email
  async function copy() {
    try {
      await navigator.clipboard.writeText(email)
      setMessage('Copied')
    } catch {
      setMessage('Select the address above to copy it manually.')
    }
  }
  return (
    <section className="fl-wrap fl-contact">
      <div className="fl-intro">
        <span className="fl-kicker">Contact FoodLink</span>
        <h1>Get in touch.</h1>
        <p>Questions about a scan, feedback on the product or a partnership idea? Email our team in Beijing.</p>
      </div>
      <div className="fl-email">
        <Mail size={30} />
        <h2>{email}</h2>
        <div className="fl-actions">
          <a className="fl-btn" href={'mailto:' + email + '?subject=FoodLink%20web%20inquiry'} onClick={() => measure('email_click')}>Email us <ArrowUpRight /></a>
          <button className="fl-btn fl-outline" onClick={copy}>{message === 'Copied' ? <Check /> : <Copy />}Copy address</button>
        </div>
        <p role="status">{message}</p>
      </div>
      <p className="fl-note">For support, include your device and browser. Please leave out private health information.</p>
    </section>
  )
}

export function Privacy() {
  return (
    <article className="fl-wrap fl-article">
      <span className="fl-kicker">FoodLink web scanner</span>
      <h1>Privacy</h1>
      <p>This notice covers the English website and guest photo scanner operated by <span lang="zh-CN">{brand.companyName}</span> in Beijing, China.</p>
      <h2>Photos and estimates</h2>
      <p>Sample meals use built-in estimates. For your own meal, the preview is prepared in your browser. Selecting Analyze meal sends a resized copy to FoodLink. AI service providers may process the photo to identify food and estimate portions and nutrition. Please avoid including faces, documents or other personal details.</p>
      <p>A guest scan does not create a food diary entry. The website keeps your preview and results in memory while the dialog is open. Server processing and operational logs are separate from this preview.</p>
      <h2>Usage limits and site storage</h2>
      <p>For guest scans, we store a random identifier in your browser and send it with the photo. The service records scan attempts and uses network information such as your IP address to limit abuse. Your browser’s site settings let you delete stored identifiers.</p>
      <h2>Optional measurement</h2>
      <p>When enabled, we ask before loading Google Analytics and Google Ads. With permission, these services can use cookies and device information to measure visits, scanner interactions and completed scans. We don’t include meal photos, ingredient names or nutrition results in those events. You can revisit your choice using Cookie settings when measurement is available.</p>
      <h2>Questions and requests</h2>
      <p>For questions about processing or requests to access or delete information, <Link to="/en/contact">contact our team</Link>. See our <a href="/privacy" lang="en">full policy in Chinese</a> for the wider FoodLink service.</p>
    </article>
  )
}
