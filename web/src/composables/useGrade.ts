import type { Grade } from '../types/quality'

export function useGrade() {
  const label = (grade: Grade) => ({ healthy: '健康', degraded: '降级', blocked: '阻断' })[grade]
  const tag = (grade: Grade) => ({ healthy: 'success', degraded: 'warning', blocked: 'danger' })[grade] as 'success' | 'warning' | 'danger'
  return { label, tag }
}
