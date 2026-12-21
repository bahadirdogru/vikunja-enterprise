// Fork: Chrome 128 (the last release for macOS 10.15) makes an element with
// `container-type` a stacking context. The open search results of a Multiselect
// then stay inside it and the next fields of a form (the task sidebar rows) paint
// over them and take their clicks. The root lifts itself while the results are
// open. happy-dom does not apply scoped styles: the rule itself is checked in
// src/helpers/containerStacking.test.ts, the class that switches it on here.
import {describe, it, expect, beforeEach, afterEach, vi} from 'vitest'
import {mount} from '@vue/test-utils'
import {nextTick} from 'vue'
import Multiselect from './Multiselect.vue'

function mountMultiselect() {
	return mount(Multiselect, {
		attachTo: document.body,
		props: {
			modelValue: [],
			searchResults: [{title: 'Alpha'}, {title: 'Beta'}],
			multiple: true,
			label: 'title',
			placeholder: 'Type to search',
			createPlaceholder: 'create',
			selectPlaceholder: 'select',
		},
		global: {
			mocks: {$t: (key: string) => key},
		},
	})
}

describe('Multiselect.vue — results above the following fields', () => {
	beforeEach(() => {
		vi.useFakeTimers()
	})

	afterEach(() => {
		vi.useRealTimers()
		document.body.innerHTML = ''
	})

	it('sets has-search-results on the root only while the list is open', async () => {
		const wrapper = mountMultiselect()
		expect(wrapper.classes()).not.toContain('has-search-results')

		const input = wrapper.find('input[role="combobox"]')
		await input.setValue('a')
		await input.trigger('keyup')
		vi.advanceTimersByTime(300)
		await nextTick()
		expect(wrapper.find('[role="listbox"]').exists()).toBe(true)
		expect(wrapper.classes()).toContain('has-search-results')

		input.element.dispatchEvent(new KeyboardEvent('keydown', {key: 'Escape', bubbles: true, cancelable: true}))
		await nextTick()
		expect(wrapper.find('[role="listbox"]').exists()).toBe(false)
		expect(wrapper.classes()).not.toContain('has-search-results')

		wrapper.unmount()
	})
})
