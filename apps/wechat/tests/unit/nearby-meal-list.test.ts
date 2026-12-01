import { nearbyMealKind, nearbyMealNutrition, nearbyMealSections, nearbyMealsUrl } from '../../src/utils/nearby-meal-list'
import type { DietRecommendationOption } from '../../src/utils/api'

// User, 2026-12-02: three options are too few, and seeing more should not mean opening the chat.
const option = (over: Partial<DietRecommendationOption>): DietRecommendationOption => ({
  title: '菜', reason: '', source: 'public_food_library', source_id: 'x', calories: 400, protein: 20, carbs: 50, fat: 10, items: [], ...over,
} as DietRecommendationOption)

describe('nearby meal list', () => {
  const canteen = option({ source_id: 'a', title: '牛肉饼', is_campus_food: true, distance_km: 0.7 })
  const shop = option({ source_id: 'b', title: '皮蛋瘦肉粥', distance_km: 0.9 })
  const mid = option({ source_id: 'c', title: '鸡蛋灌饼', is_campus_food: true, distance_km: 2.4 })
  const far = option({ source_id: 'd', title: '杂粮粥套餐', is_campus_food: true, distance_km: 4.8 })
  const own = option({ source_id: 'e', title: '本校盖饭', is_campus_food: true })
  const past = option({ source_id: 'f', title: '鸡肉饭', source: 'food_record' })

  it('groups by how far the meal is, nearest group first, the user\'s own meals last', () => {
    const sections = nearbyMealSections([canteen, shop, mid, far, own, past])
    expect(sections.map(s => s.key)).toEqual(['walk', 'near', 'far', 'history'])
    expect(sections[0].items.map(o => o.source_id)).toEqual(['a', 'b', 'e'])
    expect(sections[1].items.map(o => o.source_id)).toEqual(['c'])
    expect(sections[2].items.map(o => o.source_id)).toEqual(['d'])
    expect(sections[3].items.map(o => o.source_id)).toEqual(['f'])
  })

  it('filters by kind and drops empty groups', () => {
    expect(nearbyMealKind(canteen)).toBe('canteen')
    expect(nearbyMealKind(shop)).toBe('shop')
    expect(nearbyMealKind(past)).toBe('history')
    expect(nearbyMealSections([canteen, shop, mid, past], 'shop').map(s => [s.key, s.items.length])).toEqual([['walk', 1]])
    expect(nearbyMealSections([canteen, shop], 'history')).toEqual([])
  })

  it('builds the page url and the nutrition line', () => {
    expect(nearbyMealsUrl({ mealType: 'breakfast', mealLabel: '早餐', date: '2026-12-02' })).toBe('/packageMeal/pages/nearby/index?meal_type=breakfast&label=%E6%97%A9%E9%A4%90&date=2026-12-02')
    expect(nearbyMealNutrition(shop)).toBe('约 400 kcal · 蛋白质 20g')
    expect(nearbyMealNutrition(option({ nutrition_basis: 'unavailable' }))).toBe('营养待确认')
  })
})
