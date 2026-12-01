import { useCallback, useMemo, useRef, useState } from 'react'
import { Text, View } from '@tarojs/components'
import Taro, { useLoad } from '@tarojs/taro'
import { getAccessToken, previewMeals, type DietRecommendationOption } from '../../../utils/api'
import { currentMealLocation, mealLocationAllowed, silentMealLocation } from '../../../utils/meal-location'
import { canNavigateMeal, navigateToMeal } from '../../../utils/meal-navigation'
import { mealSource, mealTitle } from '../../../utils/meal-presentation'
import { NEARBY_MEAL_FILTERS, nearbyMealNutrition, nearbyMealSections, type NearbyMealFilter } from '../../../utils/nearby-meal-list'
import { openPetChat } from '../../../utils/pet-navigation'
import { extraPkgUrl } from '../../../utils/subpackage-extra'
import './index.scss'

type MealType = 'breakfast' | 'lunch' | 'dinner' | 'evening_snack'
const MEAL_TYPES: MealType[] = ['breakfast', 'lunch', 'dinner', 'evening_snack']
const LIST_LIMIT = 30

// The list behind the home card's three meals: what else can be eaten now, nearest first.
// It needs no model call, so it opens at once; the chat stays one tap away on every meal.
export default function NearbyMealsPage() {
  const [options, setOptions] = useState<DietRecommendationOption[]>([])
  const [notice, setNotice] = useState('')
  const [busy, setBusy] = useState(true)
  const [error, setError] = useState('')
  const [filter, setFilter] = useState<NearbyMealFilter>('all')
  const [expanded, setExpanded] = useState('')
  const [navigating, setNavigating] = useState('')
  const meal = useRef<{ type: MealType; label: string; date: string }>({ type: 'lunch', label: '', date: '' })
  const sequence = useRef(0)

  const load = useCallback(async () => {
    const seq = ++sequence.current
    const token = getAccessToken() || ''
    setBusy(true)
    setError('')
    try {
      let location = currentMealLocation(token)
      if (!location && await mealLocationAllowed()) location = await silentMealLocation(token)
      const data = await previewMeals({ meal_type: meal.current.type, location, radius_km: 5, judge_mode: 'skip', list_limit: LIST_LIMIT })
      if (seq !== sequence.current) return
      if (!Array.isArray(data?.recommendations)) throw new Error('列表响应不完整')
      setOptions(data.recommendations)
      setNotice(location ? '' : '没有定位，这里只有本校食堂和你吃过的餐。回首页点位置图标后再来看附近的。')
    } catch {
      if (seq === sequence.current) setError('这次没取到，点这里再试一次')
    } finally {
      if (seq === sequence.current) setBusy(false)
    }
  }, [])

  useLoad((params) => {
    const type = String(params?.meal_type || '') as MealType
    let label = ''
    try { label = decodeURIComponent(String(params?.label || '')) } catch { label = '' }
    meal.current = { type: MEAL_TYPES.includes(type) ? type : 'lunch', label, date: String(params?.date || '') }
    void Taro.setNavigationBarTitle({ title: `${label || '这一餐'}附近能吃的` })
    void load()
  })

  const sections = useMemo(() => nearbyMealSections(options, filter), [options, filter])

  const openDetail = useCallback((option: DietRecommendationOption) => {
    if (option.source !== 'public_food_library' || !option.source_id) return
    void Taro.navigateTo({ url: `${extraPkgUrl('/pages/food-library-detail/index')}?id=${encodeURIComponent(option.source_id)}${option.is_campus_food ? '&scene=campus' : ''}` })
  }, [])

  const chat = useCallback((option: DietRecommendationOption) => {
    openPetChat({
      source: 'home_next_meal',
      date: meal.current.date,
      mealType: meal.current.type,
      mealLabel: meal.current.label,
      basicAdvice: option.title || '',
      selectedSourceID: option.source_id,
      starterQuestion: '',
    })
  }, [])

  const navigate = useCallback(async (option: DietRecommendationOption, key: string) => {
    if (navigating) return
    setNavigating(key)
    try {
      await navigateToMeal(option)
    } catch {
      void Taro.showToast({ title: '没能打开导航', icon: 'none' })
    } finally {
      setNavigating('')
    }
  }, [navigating])

  return (
    <View className='nearby-meals'>
      <View className='nearby-meals__filters'>
        {NEARBY_MEAL_FILTERS.map(item => (
          <View key={item.key} className={`nearby-meals__filter${filter === item.key ? ' is-active' : ''}`} aria-role='button' onClick={() => setFilter(item.key)}>
            <Text>{item.label}</Text>
          </View>
        ))}
      </View>
      {!!notice && !busy && <View className='nearby-meals__notice'><Text>{notice}</Text></View>}
      {busy ? (
        <View className='nearby-meals__loading'><View className='nearby-meals__spinner' aria-label='正在获取附近餐食' /></View>
      ) : error ? (
        <View className='nearby-meals__empty' aria-role='button' onClick={() => void load()}><Text>{error}</Text></View>
      ) : sections.length === 0 ? (
        <View className='nearby-meals__empty'><Text>{filter === 'all' ? '附近还没有收录到这一餐能吃的' : '这一类暂时没有'}</Text></View>
      ) : sections.map(section => (
        <View key={section.key} className='nearby-meals__section'>
          <Text className='nearby-meals__section-title'>{section.title}</Text>
          {section.items.map((option, index) => {
            const key = `${section.key}:${option.source_id || index}`
            const open = expanded === key
            return (
              <View key={key} className='nearby-meals__card'>
                <View className='nearby-meals__summary' aria-label={`${mealTitle(option)}，${open ? '收起' : '查看'}详情`} onClick={() => setExpanded(open ? '' : key)}>
                  <View className='nearby-meals__copy'>
                    <Text className='nearby-meals__title'>{mealTitle(option)}</Text>
                    <Text className='nearby-meals__source'>{mealSource(option)}</Text>
                    <Text className='nearby-meals__nutrition'>{nearbyMealNutrition(option)}</Text>
                  </View>
                  <Text className={`nearby-meals__chevron${open ? ' is-open' : ''}`}>›</Text>
                </View>
                {open && (
                  <View className='nearby-meals__detail'>
                    {option.items?.length > 1 && option.items.map((item, itemIndex) => <Text key={`${item.name}-${itemIndex}`} className='nearby-meals__item'>{item.name} {item.amount}</Text>)}
                    {!!option.reason && <Text className='nearby-meals__reason'>{option.reason}</Text>}
                    {(option.evidence_issues || []).slice(0, 2).map(issue => <Text key={issue} className='nearby-meals__note'>{issue}</Text>)}
                    <View className='nearby-meals__actions'>
                      {canNavigateMeal(option) && (
                        <View className='nearby-meals__action' aria-role='button' onClick={() => void navigate(option, key)}>
                          {navigating === key ? <View className='nearby-meals__spinner nearby-meals__spinner--small' /> : <Text>导航</Text>}
                        </View>
                      )}
                      {option.source === 'public_food_library' && !!option.source_id && (
                        <View className='nearby-meals__action' aria-role='button' onClick={() => openDetail(option)}><Text>查看餐食</Text></View>
                      )}
                      <View className='nearby-meals__action nearby-meals__action--primary' aria-role='button' onClick={() => chat(option)}><Text>聊聊这餐</Text></View>
                    </View>
                  </View>
                )}
              </View>
            )
          })}
        </View>
      ))}
    </View>
  )
}
