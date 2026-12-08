// Calm interface (fork): toggles the `calm` class on <html> from the user's
// `calm_ui` frontend setting. All calm styles live in styles/calm and are
// scoped under `html.calm`, so turning the setting off restores upstream's look.
import {watchEffect} from 'vue'
import {createSharedComposable} from '@vueuse/core'

import {useAuthStore} from '@/stores/auth'

export const CLASS_CALM = 'calm'

export const useCalmUi = createSharedComposable(() => {
	const authStore = useAuthStore()
	watchEffect(() => {
		const enabled = authStore.settings.frontend_settings?.calm_ui !== false
		document.documentElement.classList.toggle(CLASS_CALM, enabled)
	})
})
