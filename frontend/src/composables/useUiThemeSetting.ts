// Fork: the "Interface theme" select of the general settings form, kept out of
// the upstream form so it only needs one call (docs/enterprise/theme.md § 4).
import {computed, type Ref} from 'vue'
import {useI18n} from 'vue-i18n'

import {resolveUiTheme, UI_THEMES, type UiTheme} from '@/helpers/calm/uiTheme'

interface SettingsLike {
	frontend_settings: {ui_theme?: UiTheme | null, calm_ui?: boolean}
}

export function useUiThemeSetting(settings: Ref<SettingsLike>) {
	const {t} = useI18n({useScope: 'global'})
	const uiTheme = computed({
		get: () => resolveUiTheme(settings.value.frontend_settings),
		set: (value: UiTheme) => {
			settings.value.frontend_settings.ui_theme = value
		},
	})
	const uiThemeOptions = computed(() => UI_THEMES.map(value => ({
		value,
		label: t(`user.settings.appearance.themes.${value}`),
	})))
	return {uiTheme, uiThemeOptions}
}
