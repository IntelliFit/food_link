import { resolveDeveloperAPIBaseURL } from '@/lib/developer-api'
import type { Food, Nutrient } from './meals'

const allowedImage = /^image\/(jpeg|png|webp)$/i
const sizeLimit = 12 * 1024 * 1024

export class ScanError extends Error {}

export async function preparePhoto(file: File): Promise<string> {
  if (!allowedImage.test(file.type) || file.size > sizeLimit || file.size === 0) {
    throw new ScanError('Choose a JPG, PNG or WebP photo up to 12 MB.')
  }
  const image = new Image()
  const src = URL.createObjectURL(file)
  try {
    image.src = src
    await image.decode()
    const canvas = document.createElement('canvas')
    const ctx = canvas.getContext('2d')
    if (!ctx || !image.naturalWidth || !image.naturalHeight) throw new Error()
    // Re-encode only the visible pixels, stripping camera metadata and keeping below the API limit.
    const scale = Math.min(1, 1440 / Math.max(image.naturalWidth, image.naturalHeight))
    canvas.width = Math.max(1, Math.round(image.naturalWidth * scale))
    canvas.height = Math.max(1, Math.round(image.naturalHeight * scale))
    ctx.fillStyle = '#fff'
    ctx.fillRect(0, 0, canvas.width, canvas.height)
    ctx.drawImage(image, 0, 0, canvas.width, canvas.height)
    const photo = canvas.toDataURL('image/jpeg', 0.83)
    if (!photo.startsWith('data:image/jpeg;base64,') || photo.length > 3 * 1024 * 1024) throw new Error()
    return photo
  } catch {
    throw new ScanError('We couldn’t read this photo. Try a smaller JPG or PNG.')
  } finally {
    URL.revokeObjectURL(src)
  }
}

function guestId() {
  const key = 'foodlink_guest_id'
  try {
    const saved = localStorage.getItem(key)
    if (saved && /^[A-Za-z0-9_-]{8,128}$/.test(saved)) return saved
    const id = 'web_' + Array.from(crypto.getRandomValues(new Uint8Array(16)), n => n.toString(16).padStart(2, '0')).join('')
    localStorage.setItem(key, id)
    return id
  } catch {
    throw new ScanError('Allow site storage for the daily scan limit, or explore a sample meal.')
  }
}

function positive(value: unknown): number | null {
  if (typeof value !== 'number' && !(typeof value === 'string' && value.trim())) return null
  const parsed = Number(value)
  return Number.isFinite(parsed) && parsed >= 0 ? parsed : null
}

const foodNames: Record<string, string> = {
  '米饭': 'Rice', '白米饭': 'White rice', '鸡蛋': 'Egg', '煎蛋': 'Fried egg', '水煮蛋': 'Boiled egg',
  '鸡胸肉': 'Chicken breast', '牛肉': 'Beef', '猪肉': 'Pork', '西兰花': 'Broccoli', '鸡肉': 'Chicken',
  '三文鱼': 'Salmon', '牛油果': 'Avocado', '西红柿': 'Tomato', '番茄': 'Tomato', '黄瓜': 'Cucumber',
  '面条': 'Noodles', '生菜': 'Lettuce', '苹果': 'Apple', '香蕉': 'Banana', '牛奶': 'Milk',
}

function readFood(raw: unknown): Food | null {
  if (!raw || typeof raw !== 'object') return null
  const item = raw as Record<string, unknown>
  const values = item.nutrients as Record<string, unknown> | undefined
  if (!values || typeof item.name !== 'string' || !item.name.trim()) return null
  const name = item.name.trim()
  const missing = Array.isArray(item.missing_nutrients) ? item.missing_nutrients : []
  const nutrient = (key: Nutrient) => missing.includes(key) ? null : positive(values[key])
  return {
    name: Object.hasOwn(foodNames, name) ? foodNames[name] : name,
    grams: positive(item.estimatedWeightGrams) || positive(item.originalWeightGrams) || null,
    calories: nutrient('calories'), protein: nutrient('protein'), carbs: nutrient('carbs'), fat: nutrient('fat'),
  }
}

export async function analyzePhoto(base64Image: string, signal: AbortSignal): Promise<Food[]> {
  const base = import.meta.env.DEV && !import.meta.env.VITE_API_BASE_URL ? '' : resolveDeveloperAPIBaseURL()
  const response = await fetch(base + '/api/onboarding/try', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    credentials: 'omit',
    redirect: 'error',
    body: JSON.stringify({ anon_id: guestId(), base64Image, note: 'Please give the food names in English.' }),
    signal,
  })
  const body = await response.json().catch(() => null)
  if (body?.code === 10030) throw new ScanError('You’ve used today’s free scans. Try again tomorrow or explore a sample.')
  if (body?.code === 10031 || body?.code === 10029 || response.status === 429) {
    throw new ScanError('The scanner has reached its limit. Please try later or explore a sample.')
  }
  if (response.status === 413) throw new ScanError('The image is too large. Choose a smaller photo.')
  if (!response.ok || body?.code !== 0) throw new ScanError('We couldn’t analyze this photo. Try again with a clear view of the meal.')
  const raw: unknown[] = Array.isArray(body.data?.items) ? body.data.items : []
  const items = raw.map(readFood).filter((item): item is Food => item !== null)
  if (!items.length || items.length !== raw.length || items.every(item => item.calories === null)) {
    throw new ScanError('No complete meal was detected. Try a brighter photo with the whole plate in view.')
  }
  return items
}
