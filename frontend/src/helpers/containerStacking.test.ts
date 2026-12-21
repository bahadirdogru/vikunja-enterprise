// Fork: Chrome 128 (the last release for macOS 10.15) makes every element with
// `container-type` a stacking context, so a popup inside it cannot paint above a
// positioned element that comes after the container. This inventory makes each new
// container a conscious decision: either it holds no popup that can leave it, or
// it lifts itself above what follows it.
import {describe, it, expect} from 'vitest'

const sources = import.meta.glob<string>(['/src/**/*.vue', '/src/**/*.scss'], {query: '?raw', import: 'default', eager: true})

// file → why the container is safe in Chrome 128
const knownContainers: Record<string, string> = {
	'/src/components/input/Multiselect.vue': 'lifts itself while its results are open',
	'/src/views/admin/ProjectsView.vue': 'the table container sits above the pagination',
	'/src/views/admin/OverviewView.vue': 'a card without popups',
	'/src/components/charts/NumberTile.vue': 'a tile without popups',
	'/src/views/tasks/TaskDetailView.vue': 'the sidebar is sticky, a stacking context in every browser, and comes last',
}

function ruleBody(source: string, selector: string): string {
	const start = source.indexOf(`\n${selector} {`)
	expect(start, `rule ${selector}`).toBeGreaterThan(-1)
	return source.slice(start, source.indexOf('\n}', start))
}

describe('containers in Chrome 128', () => {
	it('lists every element that becomes a container', () => {
		const found = Object.entries(sources)
			.filter(([, source]) => /container-type:\s*(inline-size|size)|container:\s*[\w-]+\s*\/\s*(inline-size|size)/.test(source))
			.map(([file]) => file)
			.sort()
		expect(found).toEqual(Object.keys(knownContainers).sort())
	})

	it('lifts the Multiselect root while the results are open', () => {
		const body = ruleBody(sources['/src/components/input/Multiselect.vue']!, '.multiselect')
		expect(body).toMatch(/container-type:\s*inline-size/)
		expect(body).toMatch(/&\.has-search-results \{\s*z-index:\s*100;/)
	})

	it('keeps the admin projects table above the pagination', () => {
		const body = ruleBody(sources['/src/views/admin/ProjectsView.vue']!, '.admin-projects .loader-container')
		expect(body).toMatch(/container-type:\s*inline-size/)
		expect(body).toMatch(/position:\s*relative;/)
		expect(body).toMatch(/z-index:\s*1;/)
	})

	it('keeps the task sidebar sticky on wide screens', () => {
		const body = ruleBody(sources['/src/views/tasks/TaskDetailView.vue']!, '.task-sidebar')
		expect(body).toMatch(/container:\s*task-sidebar \/ inline-size/)
		expect(body).toMatch(/position:\s*sticky;/)
	})
})
