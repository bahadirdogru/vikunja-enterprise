import {describe, expect, it} from 'vitest'

import {bucketSections, daySections} from './taskSections'

const now = new Date(2026, 11, 8, 10, 0, 0)
const at = (d: number, h = 17) => new Date(2026, 11, d, h, 0, 0).toISOString()

const tasks = [
	{id: 1, due_date: at(5)},          // overdue
	{id: 2, due_date: at(8, 9)},       // earlier today: overdue
	{id: 3, due_date: at(8, 17)},      // later today
	{id: 4, due_date: at(9)},          // tomorrow: week
	{id: 5, due_date: at(15)},         // day 7: week
	{id: 6, due_date: at(16)},         // day 8: later
	{id: 7, due_date: null},           // no date
	{id: 8, due_date: '0001-01-01T00:00:00Z'}, // zero date counts as none
]

describe('bucketSections', () => {
	it('groups into overdue, today, week, later and none, in that order', () => {
		const s = bucketSections(tasks, now)
		expect(s.map(x => x.key)).toEqual(['overdue', 'today', 'week', 'later', 'none'])
		expect(s.find(x => x.key === 'overdue')!.tasks.map(t => t.id)).toEqual([1, 2])
		expect(s.find(x => x.key === 'today')!.tasks.map(t => t.id)).toEqual([3])
		expect(s.find(x => x.key === 'week')!.tasks.map(t => t.id)).toEqual([4, 5])
		expect(s.find(x => x.key === 'later')!.tasks.map(t => t.id)).toEqual([6])
		expect(s.find(x => x.key === 'none')!.tasks.map(t => t.id)).toEqual([7, 8])
	})

	it('drops empty sections', () => {
		expect(bucketSections([{id: 1, due_date: null}], now).map(x => x.key)).toEqual(['none'])
	})
})

describe('daySections', () => {
	it('puts overdue first, then days in order, then tasks without date', () => {
		const s = daySections(tasks, now)
		expect(s[0].key).toBe('overdue')
		expect(s[0].tasks.map(t => t.id)).toEqual([1])
		expect(s.map(x => x.key).slice(1, -1)).toEqual(['2026-12-08', '2026-12-09', '2026-12-15', '2026-12-16'])
		expect(s.find(x => x.key === '2026-12-08')!.tasks.map(t => t.id)).toEqual([2, 3])
		expect(s.at(-1)!.key).toBe('none')
	})
})
