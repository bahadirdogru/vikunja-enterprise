import {describe, expect, it} from 'vitest'

import {resolveUiTheme, themeClasses} from './uiTheme'

describe('resolveUiTheme', () => {
	it('defaults to enterprise', () => {
		expect(resolveUiTheme(undefined)).toBe('enterprise')
		expect(resolveUiTheme({})).toBe('enterprise')
		expect(resolveUiTheme({calm_ui: true})).toBe('enterprise')
	})

	it('keeps an explicit choice', () => {
		expect(resolveUiTheme({ui_theme: 'calm'})).toBe('calm')
		expect(resolveUiTheme({ui_theme: 'upstream', calm_ui: true})).toBe('upstream')
	})

	it('reads the old calm_ui: false as upstream', () => {
		expect(resolveUiTheme({calm_ui: false})).toBe('upstream')
	})

	it('ignores an unknown value', () => {
		expect(resolveUiTheme({ui_theme: 'neon'})).toBe('enterprise')
		expect(resolveUiTheme({ui_theme: 'neon', calm_ui: false})).toBe('upstream')
	})
})

describe('themeClasses', () => {
	it('turns the calm rules on for enterprise and calm only', () => {
		expect(themeClasses('enterprise')).toEqual({calm: true, enterprise: true})
		expect(themeClasses('calm')).toEqual({calm: true, enterprise: false})
		expect(themeClasses('upstream')).toEqual({calm: false, enterprise: false})
	})
})
