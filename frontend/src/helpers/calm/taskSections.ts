// Calm interface (fork): groups a task list the way the start pages of
// Todoist, Things and Asana do, so what needs attention comes first.

export type SectionKey = 'overdue' | 'today' | 'week' | 'later' | 'none'

export interface TaskLike {
	id?: number
	due_date?: Date | string | null
}

export interface TaskSection<T> {
	key: string
	// For `buckets`: a SectionKey. For `days`: the day as YYYY-MM-DD, or 'overdue' / 'none'.
	day?: Date
	tasks: T[]
}

function validDue(task: TaskLike): Date | null {
	if (!task.due_date) {
		return null
	}
	const due = new Date(task.due_date)
	return due.getTime() > 0 ? due : null
}

function startOfDay(d: Date): Date {
	return new Date(d.getFullYear(), d.getMonth(), d.getDate())
}

function dayKey(d: Date): string {
	const m = String(d.getMonth() + 1).padStart(2, '0')
	const day = String(d.getDate()).padStart(2, '0')
	return `${d.getFullYear()}-${m}-${day}`
}

const BUCKET_ORDER: SectionKey[] = ['overdue', 'today', 'week', 'later', 'none']

// Overview: overdue, today, the next 7 days, later, no date. Order inside a
// section is kept (the server already sorts by due date and id).
export function bucketSections<T extends TaskLike>(tasks: T[], now: Date): TaskSection<T>[] {
	const today = startOfDay(now)
	const tomorrow = new Date(today.getFullYear(), today.getMonth(), today.getDate() + 1)
	const weekEnd = new Date(today.getFullYear(), today.getMonth(), today.getDate() + 8)
	const groups = new Map<SectionKey, T[]>(BUCKET_ORDER.map(k => [k, []]))

	for (const task of tasks) {
		const due = validDue(task)
		let key: SectionKey
		if (due === null) {
			key = 'none'
		} else if (due.getTime() <= now.getTime()) {
			// Past due. The overview and upcoming list open tasks only.
			key = 'overdue'
		} else if (due < tomorrow) {
			key = 'today'
		} else if (due < weekEnd) {
			key = 'week'
		} else {
			key = 'later'
		}
		groups.get(key)!.push(task)
	}

	return BUCKET_ORDER
		.map(key => ({key, tasks: groups.get(key)!}))
		.filter(s => s.tasks.length > 0)
}

// Upcoming: overdue first, then one section per day, then no date.
export function daySections<T extends TaskLike>(tasks: T[], now: Date): TaskSection<T>[] {
	const overdue: T[] = []
	const none: T[] = []
	const days = new Map<string, {day: Date, tasks: T[]}>()

	for (const task of tasks) {
		const due = validDue(task)
		if (due === null) {
			none.push(task)
			continue
		}
		if (startOfDay(due) < startOfDay(now)) {
			overdue.push(task)
			continue
		}
		const key = dayKey(due)
		if (!days.has(key)) {
			days.set(key, {day: startOfDay(due), tasks: []})
		}
		days.get(key)!.tasks.push(task)
	}

	const sections: TaskSection<T>[] = []
	if (overdue.length > 0) {
		sections.push({key: 'overdue', tasks: overdue})
	}
	for (const [key, value] of [...days.entries()].sort(([a], [b]) => a.localeCompare(b))) {
		sections.push({key, day: value.day, tasks: value.tasks})
	}
	if (none.length > 0) {
		sections.push({key: 'none', tasks: none})
	}
	return sections
}
