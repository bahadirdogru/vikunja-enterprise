// Calm interface (fork): which due-date state a task is in, for styling only.
// Overdue is already exposed by upstream as `data-is-overdue`; this adds "today".

export function isDueToday(dueDate: Date | string | null | undefined, done: boolean | undefined, now: Date): boolean {
	if (done || !dueDate) {
		return false
	}
	const due = new Date(dueDate)
	if (due.getTime() <= 0 || due.getTime() <= now.getTime()) {
		return false
	}
	return due.getFullYear() === now.getFullYear()
		&& due.getMonth() === now.getMonth()
		&& due.getDate() === now.getDate()
}
