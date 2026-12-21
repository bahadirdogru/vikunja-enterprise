// Fork: projects open on kanban unless the user chose another default view, and
// on the workflow status board when the project has one.
import {describe, expect, it} from 'vitest'
import type {ProjectView} from '@/client/generated'

import {getDefaultProjectView} from './projectView'
import {defaultFrontendSettings} from './userSettings'
import {normalizeUserSettings} from '@/client/queries/account'

const list = {id: 1, view_kind: 'list', bucket_configuration_mode: 'none'} satisfies ProjectView
const table = {id: 2, view_kind: 'table', bucket_configuration_mode: 'none'} satisfies ProjectView
const manualKanban = {id: 3, view_kind: 'kanban', bucket_configuration_mode: 'manual'} satisfies ProjectView
const statusKanban = {id: 4, view_kind: 'kanban', bucket_configuration_mode: 'status'} satisfies ProjectView

describe('default project view (fork)', () => {
	it('is kanban for a user without a stored choice', () => {
		expect(defaultFrontendSettings().default_view).toBe('kanban')
		expect(normalizeUserSettings({}).frontend_settings.default_view).toBe('kanban')
		expect(normalizeUserSettings({frontend_settings: {filter_editor_mode: 'simple'}}).frontend_settings.default_view).toBe('kanban')
	})

	it('keeps the view a user chose', () => {
		expect(normalizeUserSettings({frontend_settings: {default_view: 'list'}}).frontend_settings.default_view).toBe('list')
		expect(normalizeUserSettings({frontend_settings: {default_view: 'first'}}).frontend_settings.default_view).toBe('first')
	})

	it('prefers the status board over a manual kanban', () => {
		expect(getDefaultProjectView([list, manualKanban, statusKanban], 'kanban')).toBe(statusKanban)
		expect(getDefaultProjectView([list, statusKanban, manualKanban], 'kanban')).toBe(statusKanban)
	})

	it('uses the manual kanban when there is no status board', () => {
		expect(getDefaultProjectView([list, table, manualKanban], 'kanban')).toBe(manualKanban)
	})

	it('falls back to the first view when the project has no kanban', () => {
		expect(getDefaultProjectView([table, list], 'kanban')).toBe(table)
	})

	it('does not look for a status board for other preferred kinds', () => {
		expect(getDefaultProjectView([statusKanban, list], 'list')).toBe(list)
		expect(getDefaultProjectView([list, statusKanban], 'first')).toBe(list)
	})
})
