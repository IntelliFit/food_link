import { decodeRouteParam } from '../../src/utils/route-param'

describe('decodeRouteParam', () => {
  it('restores text that was encoded into a page address', () => {
    const text = '胡萝卜豆芽豆腐香菇韭菜素包子38g'
    expect(decodeRouteParam(encodeURIComponent(text))).toBe(text)
  })

  it('keeps plain text and dates unchanged', () => {
    expect(decodeRouteParam('2026-12-01')).toBe('2026-12-01')
    expect(decodeRouteParam('牛奶 250ml')).toBe('牛奶 250ml')
  })

  it('returns the raw value when it cannot be decoded', () => {
    expect(decodeRouteParam('糖度 50% 的奶茶')).toBe('糖度 50% 的奶茶')
  })

  it('treats a missing or non-text value as empty', () => {
    expect(decodeRouteParam(undefined)).toBe('')
    expect(decodeRouteParam(null)).toBe('')
    expect(decodeRouteParam(12)).toBe('')
  })
})
