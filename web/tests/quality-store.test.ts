import { setActivePinia, createPinia } from 'pinia'
import { beforeEach, describe, expect, it } from 'vitest'
import { useQualityStore } from '../src/stores/quality'

describe('quality store', () => {
  beforeEach(() => setActivePinia(createPinia()))
  it('keeps blocked issues visible for review', () => {
    const store = useQualityStore()
    expect(store.issues.filter((item) => item.grade === 'blocked')).toHaveLength(2)
    expect(store.metrics.find((item) => item.label === '隔离观测')?.value).toBe('37')
  })
})
