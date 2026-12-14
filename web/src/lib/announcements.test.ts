import { describe, expect, it } from 'vitest'
import { postableAudiences } from './announcements'

describe('postableAudiences', () => {
  it('lets admins address any audience', () => {
    expect(postableAudiences('admin')).toEqual(['team', 'leads', 'everyone'])
  })
  it('lets leads post to their team only', () => {
    expect(postableAudiences('lead')).toEqual(['team'])
  })
  it('lets viewers address leads or everyone', () => {
    expect(postableAudiences('viewer')).toEqual(['leads', 'everyone'])
  })
  it('forbids members', () => {
    expect(postableAudiences('member')).toEqual([])
  })
})
