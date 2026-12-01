import type { DietRecommendationOption } from './api'

// The list behind the home card's three meals: everything that can be eaten now, grouped by how
// far it is. The server orders the options (nearest tier first); the page only groups and filters.

export type NearbyMealFilter = 'all' | 'canteen' | 'shop' | 'history'
export type NearbyMealKind = Exclude<NearbyMealFilter, 'all'>

export const NEARBY_MEAL_FILTERS: Array<{ key: NearbyMealFilter; label: string }> = [
  { key: 'all', label: '全部' },
  { key: 'canteen', label: '食堂' },
  { key: 'shop', label: '餐馆' },
  { key: 'history', label: '吃过的' },
]

/** Same tiers as the server's mealReachTiersKM. */
const WALK_KM = 1.5
const NEAR_KM = 3

export interface NearbyMealSection {
  key: 'walk' | 'near' | 'far' | 'history'
  title: string
  items: DietRecommendationOption[]
}

export function nearbyMealKind(option: DietRecommendationOption): NearbyMealKind {
  if (option.source === 'food_record') return 'history'
  return option.is_campus_food ? 'canteen' : 'shop'
}

export function nearbyMealSections(options: DietRecommendationOption[], filter: NearbyMealFilter = 'all'): NearbyMealSection[] {
  const sections: NearbyMealSection[] = [
    { key: 'walk', title: '走路能到（1.5 公里内）', items: [] },
    { key: 'near', title: '稍远一些（3 公里内）', items: [] },
    { key: 'far', title: '更远', items: [] },
    { key: 'history', title: '你吃过的', items: [] },
  ]
  for (const option of options) {
    const kind = nearbyMealKind(option)
    if (filter !== 'all' && filter !== kind) continue
    if (kind === 'history') sections[3].items.push(option)
    // No distance means the user's own school searched without a location: treated as near.
    else if (typeof option.distance_km !== 'number' || option.distance_km <= WALK_KM) sections[0].items.push(option)
    else if (option.distance_km <= NEAR_KM) sections[1].items.push(option)
    else sections[2].items.push(option)
  }
  return sections.filter(section => section.items.length > 0)
}

export function nearbyMealsUrl(meal: { mealType: string; mealLabel?: string; date?: string }): string {
  const params: Array<[string, string]> = [['meal_type', meal.mealType], ['label', meal.mealLabel || ''], ['date', meal.date || '']]
  return `/packageMeal/pages/nearby/index?${params.filter(([, value]) => value).map(([key, value]) => `${key}=${encodeURIComponent(value)}`).join('&')}`
}

/** "约 413 kcal · 蛋白质 20g", or a plain note when the nutrition is not known. */
export function nearbyMealNutrition(option: DietRecommendationOption): string {
  if (option.nutrition_basis === 'unavailable' || !(option.calories > 0)) return '营养待确认'
  return `约 ${Math.round(option.calories)} kcal · 蛋白质 ${Math.round(option.protein)}g`
}
