import { useRef, useState } from 'react'
import { Link } from 'react-router-dom'
import { ArrowLeft, ArrowRight, ArrowUpRight, Check, CirclePlay, Plus, Sparkles } from 'lucide-react'
import { display, salmon, samples, totals } from './meals'
import { MacroSummary, PhotoButton, type SelectMeal } from './Scanner'

function Bowl({ select }: { select: SelectMeal }) {
  return (
    <div className="fl-visual">
      <div className="fl-bowl">
        <img alt="A grilled salmon rice bowl with avocado, edamame and tomatoes"
          src={salmon.image} srcSet={salmon.image + ' 600w, /images/meals/salmon-1060.webp 1060w'}
          sizes="(max-width: 760px) 78vw, (max-width: 1270px) 39vw, 500px"
          width="1060" height="1060" fetchPriority="high" />
        {salmon.items.slice(0, 3).map(item => (
          <button key={item.name} className={'fl-pin fl-pin-' + item.name.toLowerCase()}
            onClick={() => select({ meal: salmon })} aria-label={'View ' + item.name + ' in the sample breakdown'}>
            <i aria-hidden="true" />{item.name}<span>{item.grams}g</span>
          </button>
        ))}
      </div>
      <button className="fl-bowl-result" aria-label="View sample salmon bowl breakdown" onClick={() => select({ meal: salmon })}>
        <MacroSummary values={totals(salmon.items)} />
      </button>
    </div>
  )
}

export function Home({ select }: { select: SelectMeal }) {
  return (
    <section className="fl-hero">
      <div className="fl-wrap fl-hero-inner">
        <div className="fl-copy">
          <span className="fl-badge"><Sparkles size={16} />AI-powered food scanner</span>
          <h1>Know what’s<br />on <em>your plate.</em></h1>
          <p>Get an estimate of calories, protein, carbs, and fat from a single photo of your meal.</p>
          <div className="fl-actions">
            <PhotoButton select={select} />
            <button className="fl-btn fl-outline" onClick={() => select({ meal: salmon })}>
              <CirclePlay /> Try a sample
            </button>
          </div>
          <div className="fl-benefits">
            <span><Check />Free to try</span><span><Check />No sign-up needed</span>
          </div>
        </div>
        <Bowl select={select} />
      </div>
    </section>
  )
}

export function Gallery({ select }: { select: SelectMeal }) {
  const track = useRef<HTMLDivElement>(null)
  const [edges, setEdges] = useState({ start: true, end: false })
  function move(direction: number) {
    const el = track.current!
    const step = (el.children[1] as HTMLElement).offsetLeft - (el.children[0] as HTMLElement).offsetLeft
    el.scrollBy({ left: direction * step, behavior: matchMedia('(prefers-reduced-motion: reduce)').matches ? 'instant' : 'smooth' })
  }
  return (
    <section className="fl-gallery" aria-labelledby="samples-title">
      <div className="fl-wrap">
        <div className="fl-section-line">
          <h2 id="samples-title">Explore sample meals</h2>
          <div>
            <button className="fl-round" disabled={edges.start} aria-label="Previous meals" onClick={() => move(-1)}><ArrowLeft /></button>
            <button className="fl-round" disabled={edges.end} aria-label="More meals" onClick={() => move(1)}><ArrowRight /></button>
          </div>
        </div>
        <div className="fl-track" ref={track} onScroll={e => {
          const el = e.currentTarget
          const start = el.scrollLeft < 2
          const end = el.scrollLeft + el.clientWidth >= el.scrollWidth - 2
          if (edges.start !== start || edges.end !== end) setEdges({ start, end })
        }}>
          {samples.map(meal => (
            <button key={meal.name} className="fl-tile" onClick={() => select({ meal })}>
              <div><img src={meal.image} width="600" height="410" loading="lazy" alt="" />
                <span><ArrowUpRight size={17} /></span>
              </div>
              <h3>{meal.name}</h3>
              <p>{display(totals(meal.items).calories)} kcal</p>
            </button>
          ))}
        </div>
      </div>
    </section>
  )
}

const faq = [
  ['How does FoodLink estimate calories?', 'FoodLink identifies the foods in your photo, estimates portions and looks for matches in its nutrition library. It adds the estimates for each food to give you a meal total.'],
  ['How can I get a better estimate?', 'Use a clear photo with the whole plate in view. Take it in good light from above. Oils, dressings and hidden ingredients are hard to see, so check each item and adjust the portion if needed.'],
  ['Can I scan a meal without signing up?', 'Yes. You can try the web scanner without an account or an app. Free scans have daily limits. You can explore sample meals as often as you like.'],
  ['Are my sample meals uploaded?', 'The sample breakdowns are built into the site. If you choose your own photo, it stays in your browser until you select Analyze meal.'],
]

export function FAQ() {
  return (
    <section className="fl-wrap fl-faq">
      <div><h2>Common questions</h2><Link className="fl-text" to="/en/contact">Contact us <ArrowRight /></Link></div>
      <div>
        {faq.map(([q, a]) => (
          <details key={q}><summary>{q}<Plus /></summary><p>{a}</p></details>
        ))}
      </div>
    </section>
  )
}
