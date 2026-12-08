// Upstream contract of the calm interface and the enterprise theme
// (DESIGN.md § Calm interface, docs/enterprise/theme.md § 4).
//
// The calm and enterprise styles target classes, attributes and custom
// properties in upstream components. When an upstream merge renames one, the
// rule stops matching and that element silently falls back to upstream's look.
// This test fails instead, and names the file and the hook that went missing.
import {readFileSync} from 'node:fs'
import {resolve} from 'node:path'
import {describe, expect, it} from 'vitest'

// Vitest runs from frontend/ (pnpm test:unit, vitest --dir ./src).
const SRC = resolve(process.cwd(), 'src') + '/'

const CONTRACT: Record<string, string[]> = {
	'components/tasks/partials/SingleTaskInProject.vue': ['single-task', 'data-is-overdue', 'data-due-today', 'dueDate', 'task-project', 'task-link', 'color-bubble', 'project-task-icon'],
	'components/tasks/partials/KanbanCard.vue': ['data-is-overdue', 'data-due-today', 'has-custom-background-color', '--task-color', 'due-date', 'data-task-id', 'task-progress', 'footer'],
	'components/tasks/partials/PriorityLabel.vue': ['priority-label', 'data-priority'],
	'components/tasks/partials/Label.vue': ['class="tag"'],
	'composables/useLabelStyles.ts': ['--label-color'],
	'components/tasks/partials/TaskPropertyRow.vue': ['class="property"', 'is-set'],
	'components/project/partials/ProjectCard.vue': ['project-card', 'project-title', 'project-title-text'],
	'components/misc/Done.vue': ['is-done'],
	'views/tasks/TaskDetailView.vue': ['button--mark-done', 'is-pending', 'sidebar-toolbar', 'property-list'],
	'components/project/views/ProjectTable.vue': ['project-table'],
	'components/misc/Dropdown.vue': ['dropdown-content'],
	'components/misc/Popup.vue': ['class="popup"'],
	'components/gantt/GanttRowBars.vue': ['gantt-bar', 'gantt-parent-bar', 'gantt-bar-text'],
	'components/home/Navigation.vue': ['menu-list', 'router-link-exact-active'],
	'components/input/Button.vue': ['--button-text-color', 'class="button"'],
	'views/Home.vue': ['has-text-centered', 'CalmApprovalsHint'],
	'views/tasks/ShowTasks.vue': ['CalmTaskSections'],
	'App.vue': ['useCalmUi()'],
	'styles/global.scss': ['@import "calm"'],
	'styles/custom-properties/colors.scss': ['--primary-h', '--danger-h', '--success-h', '--warning-dark', '--site-background'],
}

describe('upstream contract of the calm interface and enterprise theme', () => {
	for (const [file, hooks] of Object.entries(CONTRACT)) {
		it(`${file} still has ${hooks.join(', ')}`, () => {
			const source = readFileSync(SRC + file, 'utf8')
			const missing = hooks.filter(hook => !source.includes(hook))
			expect(missing, `missing in ${file}`).toEqual([])
		})
	}
})
