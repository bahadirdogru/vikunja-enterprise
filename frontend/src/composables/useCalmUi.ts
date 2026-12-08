// Fork: the interface theme (docs/enterprise/theme.md § 4). Sets `calm` and
// `theme-enterprise` on <html> from the user's `ui_theme` frontend setting.
// The calm rules live in styles/calm, the enterprise tokens in styles/enterprise,
// both scoped under those classes, so the "upstream" theme is upstream's look.
import {computed, ref, watchEffect} from 'vue'
import {createSharedComposable, useMutationObserver} from '@vueuse/core'

import {useAuthStore} from '@/stores/auth'
import {resolveUiTheme, themeClasses} from '@/helpers/calm/uiTheme'

export const CLASS_CALM = 'calm'
export const CLASS_ENTERPRISE = 'theme-enterprise'

export function useUiTheme() {
	const authStore = useAuthStore()
	return computed(() => resolveUiTheme(authStore.settings.frontend_settings))
}

// Whether the calm rules are on for the current user.
export function useCalmEnabled() {
	const theme = useUiTheme()
	return computed(() => themeClasses(theme.value).calm)
}

export const useCalmUi = createSharedComposable(() => {
	const theme = useUiTheme()
	watchEffect(() => {
		const classes = themeClasses(theme.value)
		document.documentElement.classList.toggle(CLASS_CALM, classes.calm)
		document.documentElement.classList.toggle(CLASS_ENTERPRISE, classes.enterprise)
	})
})

// Whether the `calm` class is on <html>, for components that must not depend on
// the user store (charts are also rendered in tests and previews without one).
export function useCalmClass() {
	const root = typeof document === 'undefined' ? null : document.documentElement
	const active = ref(root?.classList.contains(CLASS_CALM) ?? false)
	if (root) {
		useMutationObserver(root, () => {
			active.value = root.classList.contains(CLASS_CALM)
		}, {attributes: true, attributeFilter: ['class']})
	}
	return active
}
