import { describe, expect, it } from 'vitest'
import { ApiError } from '@/api/client'
import { classifyOperationError } from './operation'

describe('operation service error semantics', () => {
  it('classifies backend failures as unavailable rather than empty success', () => {
    expect(classifyOperationError(new ApiError('backend unavailable', 503, 'SERVICE_UNAVAILABLE'))).toBe('UNAVAILABLE')
    expect(classifyOperationError(new ApiError('not found', 404, 'NOT_FOUND'))).toBe('NOT_FOUND')
  })
})
