import {describe, expect, it} from 'vitest'

import {isDueToday} from './dueState'

describe('isDueToday', () => {
	const now = new Date(2026, 11, 8, 10, 0, 0)

	it('is true for a later time today', () => {
		expect(isDueToday(new Date(2026, 11, 8, 17, 0, 0), false, now)).toBe(true)
	})

	it('is false once the due time has passed (that is overdue)', () => {
		expect(isDueToday(new Date(2026, 11, 8, 9, 0, 0), false, now)).toBe(false)
	})

	it('is false for tomorrow', () => {
		expect(isDueToday(new Date(2026, 11, 9, 9, 0, 0), false, now)).toBe(false)
	})

	it('is false for done tasks and missing dates', () => {
		expect(isDueToday(new Date(2026, 11, 8, 17, 0, 0), true, now)).toBe(false)
		expect(isDueToday(null, false, now)).toBe(false)
		expect(isDueToday('0001-01-01T00:00:00Z', false, now)).toBe(false)
	})

	it('accepts ISO strings', () => {
		expect(isDueToday(new Date(2026, 11, 8, 18, 0, 0).toISOString(), false, now)).toBe(true)
	})
})
