import {describe, expect, it} from 'vitest'

import {PRIORITY_RAMP, calmOrdinalColors} from './chartColors'

describe('calmOrdinalColors', () => {
	it('maps priority groups onto the ramp, other and none neutral', () => {
		const colors = calmOrdinalColors([
			{label_code: 'priority.5'},
			{label_code: 'priority.1'},
			{other: true},
			{none: true},
		], 'N')
		expect(colors).toEqual([PRIORITY_RAMP['priority.5'], PRIORITY_RAMP['priority.1'], 'N', 'N'])
	})

	it('ends the ramp in the two signal colours', () => {
		expect(PRIORITY_RAMP['priority.5']).toContain('--danger')
		expect(PRIORITY_RAMP['priority.4']).toContain('--calm-warning')
	})

	it('leaves non-ordinal groups to the palette', () => {
		expect(calmOrdinalColors([{label_code: 'priority.2'}, {label_code: 'status_category.done'}], 'N')).toBeNull()
		expect(calmOrdinalColors([{}], 'N')).toBeNull()
		expect(calmOrdinalColors([{none: true}], 'N')).toBeNull()
	})
})
