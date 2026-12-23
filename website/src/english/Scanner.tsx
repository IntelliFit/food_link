import { useEffect, useRef, useState } from 'react'
import { Camera, ChevronDown, Flame, ImagePlus, LoaderCircle, ScanLine, Upload, X } from 'lucide-react'
import { display, salmon, totals, type Meal, type Nutrition } from './meals'
import { analyzePhoto, preparePhoto, ScanError } from './scan'
import { measure } from './metrics'

export type Selection = { meal: Meal } | { file: File }
export type SelectMeal = (selection: Selection) => void

export function PhotoButton({ select, replace = false }: { select: SelectMeal; replace?: boolean }) {
  const input = useRef<HTMLInputElement>(null)
  return (
    <>
      <input hidden ref={input} type="file" accept="image/jpeg,image/png,image/webp" aria-label="Meal photo"
        onChange={e => {
          const file = e.target.files?.[0]
          if (file) select({ file })
          e.target.value = ''
        }} />
      <button className={'fl-btn' + (replace ? ' fl-outline' : '')} onClick={() => input.current?.click()}>
        {replace ? <ImagePlus /> : <Camera />} {replace ? 'Choose another photo' : 'Upload a photo'}
      </button>
    </>
  )
}

export function ScannerPage({ select }: { select: SelectMeal }) {
  const [drag, setDrag] = useState(false)
  return (
    <section className="fl-wrap fl-tool">
      <div className="fl-intro">
        <span className="fl-kicker">AI calorie scanner</span>
        <h1>Scan your meal.</h1>
        <p>Get an estimate of calories and macros from one photo. No account needed.</p>
      </div>
      <div className={'fl-drop' + (drag ? ' is-dragging' : '')}
        onDragOver={e => { e.preventDefault(); setDrag(true) }}
        onDragLeave={() => setDrag(false)}
        onDrop={e => {
          e.preventDefault()
          setDrag(false)
          if (e.dataTransfer.files[0]) select({ file: e.dataTransfer.files[0] })
        }}>
        <Upload size={34} />
        <h2>Choose a meal photo<span> or drop it here</span></h2>
        <p>JPG, PNG or WebP up to 12 MB</p>
        <PhotoButton select={select} />
        <p>You’ll see a preview before sending your photo.</p>
      </div>
      <button className="fl-text" onClick={() => select({ meal: salmon })}>Try the salmon bowl example →</button>
    </section>
  )
}

export function MacroSummary({ values }: { values: Nutrition }) {
  return (
    <div className="fl-macros">
      <div className="fl-energy">
        <span className="fl-flame"><Flame size={22} /></span>
        <div><strong>{display(values.calories)}</strong> kcal</div>
      </div>
      {(['protein', 'carbs', 'fat'] as const).map(key => (
        <div key={key} className={'fl-macro fl-' + key}>
          <span>{key}</span>
          <strong>{display(values[key], 'g')}</strong>
        </div>
      ))}
    </div>
  )
}

function Breakdown({ meal }: { meal: Meal }) {
  const [portion, setPortion] = useState(1)
  const values = totals(meal.items, portion)
  return (
    <>
      <div className="fl-portions" role="group" aria-label="Portion size">
        <span>Portion</span>
        {[0.5, 1, 1.5, 2].map(n => (
          <button key={n} aria-pressed={portion === n} onClick={() => setPortion(n)}>{n}×</button>
        ))}
      </div>
      <div aria-live="polite"><MacroSummary values={values} /></div>
      <div className="fl-ingredients">
        {meal.items.map((item, i) => (
          <details key={i}>
            <summary><ChevronDown size={15} /><b>{item.name}</b>
              <span>{display(item.grams, ' g', portion)}</span>
              <strong>{display(item.calories, ' kcal', portion)}</strong>
            </summary>
            <p>Protein {display(item.protein, 'g', portion)} · Carbs {display(item.carbs, 'g', portion)} · Fat {display(item.fat, 'g', portion)}</p>
          </details>
        ))}
      </div>
      {Object.values(values).some(n => n === null) && <p>A dash means some nutrition data is unavailable.</p>}
      <p className="fl-note">Estimates vary with portions, sauces and cooking methods. For general information only.</p>
    </>
  )
}

export function MealDialog({ selection, select, close }: { selection: Selection; select: SelectMeal; close: () => void }) {
  const dialog = useRef<HTMLDialogElement>(null)
  const request = useRef<AbortController | null>(null)
  const example = 'meal' in selection
  const [meal, setMeal] = useState<Meal | null>(example ? selection.meal : null)
  const [photo, setPhoto] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  useEffect(() => {
    const el = dialog.current!
    el.showModal()
    const previous = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    let active = true
    if ('file' in selection) {
      preparePhoto(selection.file).then(src => {
        if (active) setPhoto(src)
      }).catch(e => { if (active) setError(e.message) })
    }
    return () => {
      active = false
      request.current?.abort()
      el.close()
      document.body.style.overflow = previous
    }
  }, [selection])

  async function scan() {
    if (!photo || request.current) return
    const controller = new AbortController()
    request.current = controller
    const timer = window.setTimeout(() => controller.abort('timeout'), 90000)
    setBusy(true)
    setError('')
    measure('scan_start')
    try {
      const items = await analyzePhoto(photo, controller.signal)
      if (controller.signal.aborted) return
      setMeal({ name: 'Your meal', image: photo, items })
      measure('scan_complete')
      dialog.current?.scrollTo(0, 0)
    } catch (e) {
      if (controller.signal.aborted && controller.signal.reason !== 'timeout') return
      setError(e instanceof ScanError ? e.message : 'We couldn’t reach the scanner. Check your connection and try again.')
      measure('scan_error')
    } finally {
      window.clearTimeout(timer)
      request.current = null
      setBusy(false)
    }
  }

  return (
    <dialog ref={dialog} className="fl-modal" aria-labelledby="meal-title" onCancel={close}
      onClick={e => { if (e.target === e.currentTarget) close() }}>
      <div className="fl-dialog-body">
        <button className="fl-round fl-close" aria-label="Close" onClick={close}><X /></button>
        <div className="fl-result-head">
          {meal && <img src={meal.image} alt="" />}
          <div>
            <span className="fl-kicker">{example ? 'Sample estimate' : meal ? 'AI estimate' : 'Meal scanner'}</span>
            <h2 id="meal-title">{meal?.name ?? 'Check your photo'}</h2>
          </div>
        </div>
        {meal ? <Breakdown meal={meal} /> : (
          <>
            {photo ? <img className="fl-preview" src={photo} alt="Your meal preview" /> :
              !error && <LoaderCircle className="fl-spin" aria-label="Preparing photo" />}
            {error && <p className="fl-error" role="alert">{error}</p>}
            {photo && <p className="fl-note">Select Analyze meal to send this photo to FoodLink and its AI providers. Keep faces and personal details out of frame. <a href="/en/privacy" target="_blank" rel="noopener">Privacy</a></p>}
          </>
        )}
        <div className="fl-dialog-actions">
          {photo && !meal && (
            <button className="fl-btn" onClick={scan} disabled={busy} aria-busy={busy}>
              {busy ? <LoaderCircle className="fl-spin" aria-label="Analyzing meal" /> : <><ScanLine /> Analyze meal</>}
            </button>
          )}
          {busy ? <button className="fl-text" onClick={close}>Cancel</button> :
            <PhotoButton select={select} replace={!example} />}
        </div>
      </div>
    </dialog>
  )
}
