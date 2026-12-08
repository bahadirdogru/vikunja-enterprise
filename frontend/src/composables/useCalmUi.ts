// Calm interface (fork): toggles the `calm` class on <html> from the user's
// `calm_ui` frontend setting. All calm styles live in styles/calm and are
// scoped under `html.calm`, so turning the setting off restores upstream's look.
import {computed, watchEffect} from 'vue'
import {createSharedComposable} from '@vueuse/core'

import {useAuthStore} from '@/stores/auth'

export const CLASS_CALM = 'calm'

// Whether the calm interface is on for the current user (default: on).
export function useCalmEnabled() {
	const authStore = useAuthStore()
	return computed(() => authStore.settings.frontend_settings?.calm_ui !== false)
}

export const useCalmUi = createSharedComposable(() => {
	const enabled = useCalmEnabled()
	watchEffect(() => {
		document.documentElement.classList.toggle(CLASS_CALM, enabled.value)
	})
})
