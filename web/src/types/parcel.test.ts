import { describe, expect, it } from 'vitest'
import type { Parcel } from './index'

describe('idea parcel contract', () => {
  it('keeps visibility explicit', () => {
    const parcel: Parcel = { id: '1', site_id: 'w', title: 'Boss', body: '', type: 'mechanic', visibility: 'private', status: 'draft', priority: 5, tags: [], creator_id: 'u', updated_at: new Date(0).toISOString() }
    expect(parcel.visibility).toBe('private')
  })
})
