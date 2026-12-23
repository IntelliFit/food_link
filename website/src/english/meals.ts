export type Nutrient = 'calories' | 'protein' | 'carbs' | 'fat'
export type Nutrition = Record<Nutrient, number | null>
export type Food = Nutrition & { name: string; grams: number | null }
export type Meal = { name: string; image: string; items: Food[] }

function food(name: string, grams: number, calories: number, protein: number, carbs: number, fat: number): Food {
  return { name, grams, calories, protein, carbs, fat }
}

// Illustrative portions for the photos, never substituted for a scan response.
export const salmon: Meal = {
  name: 'Grilled salmon bowl',
  image: '/images/meals/salmon-600.webp',
  items: [
    food('Salmon', 120, 248, 27, 0, 15),
    food('Avocado', 60, 96, 1, 5, 9),
    food('Rice', 130, 169, 4, 37, 0),
    food('Edamame', 40, 49, 5, 4, 2),
    food('Salad & tomatoes', 85, 22, 1, 4, 0),
  ],
}

function sample(id: string, name: string, ...items: Food[]): Meal {
  return { image: '/images/meals/' + id + '.webp', name, items }
}

export const samples = [
  sample('grain-salad', 'Chicken & steak salad',
    food('Chicken breast', 85, 140, 26, 0, 3), food('Grilled steak', 65, 135, 18, 0, 7),
    food('Quinoa', 110, 132, 5, 23, 2), food('Vegetables & dressing', 105, 78, 2, 8, 4)),
  sample('egg-noodles', 'Tomato & egg noodles',
    food('Wheat noodles', 195, 271, 9, 52, 3), food('Scrambled eggs', 95, 143, 12, 1, 10),
    food('Tomatoes & spinach', 140, 32, 2, 6, 0), food('Cooking oil', 6, 54, 0, 0, 6)),
  sample('ham-sub', 'Ham & cheese sub',
    food('Bread roll', 95, 255, 9, 49, 3), food('Sliced ham', 70, 99, 15, 1, 4),
    food('Cheese', 25, 94, 6, 1, 7), food('Salad vegetables', 65, 14, 1, 3, 0)),
  sample('beef-rice', 'Beef & onion rice bowl',
    food('Sliced beef', 110, 251, 29, 0, 15), food('White rice', 180, 234, 5, 51, 1),
    food('Onion & sauce', 65, 58, 1, 9, 2)),
  sample('pork-buns', 'Steamed pork buns',
    food('Steamed dough', 120, 276, 8, 57, 2), food('Seasoned pork filling', 65, 158, 10, 3, 12)),
  sample('chili-noodles', 'Chili beef noodles',
    food('Wide noodles', 195, 271, 9, 52, 3), food('Braised beef', 85, 187, 23, 1, 10),
    food('Bok choy', 75, 11, 1, 2, 0), food('Chili oil', 12, 108, 0, 0, 12)),
]

export function totals(items: Food[], portion = 1): Nutrition {
  function sum(key: Nutrient) {
    if (!items.length || items.some(item => item[key] === null)) return null
    return Math.round(items.reduce((s, item) => s + (item[key] ?? 0), 0) * portion)
  }
  return { calories: sum('calories'), protein: sum('protein'), carbs: sum('carbs'), fat: sum('fat') }
}

export function display(value: number | null, unit = '', factor = 1) {
  return value === null ? '—' : Math.round(value * factor) + unit
}
