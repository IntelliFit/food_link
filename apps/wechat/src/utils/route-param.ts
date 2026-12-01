/**
 * 小程序页面参数不会自动解码：跳转时用 encodeURIComponent 拼进地址的文字，
 * 目标页要自己解码，否则用户看到的是一串 %E8%83%A1…。
 * 值本身含有不成对的 % 时解码会抛错，此时按原样返回。
 */
export function decodeRouteParam(value: unknown): string {
  const raw = typeof value === 'string' ? value : ''
  if (!raw) return ''
  try {
    return decodeURIComponent(raw)
  } catch {
    return raw
  }
}
