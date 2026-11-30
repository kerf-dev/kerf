import type { ContainerRecommendation, ContainerResources } from '@/api/types'
import { parseQuantity } from '@/lib/format'

// stepped reports whether a live value lies strictly between the snapshot and the recommendation:
// the max-change guardrail applied only part of the change.
export function stepped(c: ContainerRecommendation, live: ContainerResources): boolean {
  return (['requests', 'limits'] as const).some((k) =>
    (['cpu', 'memory'] as const).some((r) => {
      const [a, b, v] = [c.current[k]?.[r], c.recommended[k]?.[r], live[k]?.[r]].map(parseQuantity)
      return a != null && b != null && v != null && Math.min(a, b) < v && v < Math.max(a, b)
    }),
  )
}
