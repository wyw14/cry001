import { describe, expect, it } from 'vitest'
import type { Card } from './index'

describe('idea card contract', () => {
  it('keeps visibility explicit', () => {
    const card: Card = { id: '1', workspace_id: 'w', title: 'Boss', body: '', type: 'mechanic', visibility: 'private', status: 'draft', priority: 5, tags: [], creator_id: 'u', updated_at: new Date(0).toISOString() }
    expect(card.visibility).toBe('private')
  })
})
