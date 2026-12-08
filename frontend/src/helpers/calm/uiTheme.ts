// Fork: which interface theme a user gets.
//   enterprise: calm rules + the enterprise palette, type and surfaces (default)
//   calm:       calm rules on upstream's palette
//   upstream:   upstream Vikunja unchanged
// `calm_ui: false` from before the theme setting existed means "upstream".
// docs/enterprise/theme.md § 4.

export const UI_THEMES = ['enterprise', 'calm', 'upstream'] as const
export type UiTheme = typeof UI_THEMES[number]

export const DEFAULT_UI_THEME: UiTheme = 'enterprise'

export function resolveUiTheme(settings: {ui_theme?: string | null, calm_ui?: boolean | null} | null | undefined): UiTheme {
	const chosen = settings?.ui_theme
	if (chosen && (UI_THEMES as readonly string[]).includes(chosen)) {
		return chosen as UiTheme
	}
	if (settings?.calm_ui === false) {
		return 'upstream'
	}
	return DEFAULT_UI_THEME
}

// The classes on <html> for a theme: `calm` for the rules, `theme-enterprise`
// for the enterprise tokens.
export function themeClasses(theme: UiTheme): {calm: boolean, enterprise: boolean} {
	return {calm: theme !== 'upstream', enterprise: theme === 'enterprise'}
}
