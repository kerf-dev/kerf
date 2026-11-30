import { describe, expect, it } from 'vitest'
import type { ContainerRecommendation } from '@/api/types'
import { stepped } from './live'

const c = {
  name: 'webhook',
  current: { requests: { cpu: '1', memory: '128Mi' } },
  recommended: { requests: { cpu: '10m', memory: '32Mi' } },
} as ContainerRecommendation

describe('stepped', () => {
  it('is true when the guardrail applied part of the change', () => {
    expect(stepped(c, { name: 'webhook', requests: { cpu: '500m', memory: '64Mi' } })).toBe(true)
  })
  it('is false at the recommendation or before the apply', () => {
    expect(stepped(c, { name: 'webhook', requests: { cpu: '10m', memory: '32Mi' } })).toBe(false)
    expect(stepped(c, { name: 'webhook', requests: { cpu: '1', memory: '128Mi' } })).toBe(false)
  })
})
