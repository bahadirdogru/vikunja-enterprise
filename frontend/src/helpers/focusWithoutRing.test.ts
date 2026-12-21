import {describe, it, expect, beforeEach, afterEach, vi} from 'vitest'
import {focusWithoutRing, __resetFocusVisibleSupportForTest} from './focusWithoutRing'

// A browser that knows the option reads it from the options object; one that does
// not (Chrome 128) never touches it.
function stubFocus(knowsFocusVisible: boolean) {
	const original = HTMLElement.prototype.focus
	const spy = vi.fn(function (this: HTMLElement, options?: FocusOptions) {
		if (knowsFocusVisible) {
			void options?.focusVisible
		}
		original.call(this)
	})
	HTMLElement.prototype.focus = spy
	return {spy, restore: () => { HTMLElement.prototype.focus = original }}
}

function row() {
	const element = document.createElement('div')
	element.tabIndex = 0
	document.body.append(element)
	return element
}

describe('focusWithoutRing', () => {
	let restore: () => void = () => {}

	beforeEach(() => {
		__resetFocusVisibleSupportForTest()
	})

	afterEach(() => {
		restore()
		document.body.innerHTML = ''
	})

	it('passes focusVisible: false and leaves the element alone where the browser knows the option', () => {
		const stub = stubFocus(true)
		restore = stub.restore
		const element = row()

		focusWithoutRing(element)

		expect(document.activeElement).toBe(element)
		expect(stub.spy.mock.calls[0]![0]!.focusVisible).toBe(false)
		expect(element.hasAttribute('data-focus-ring-hidden')).toBe(false)
		expect(element.style.getPropertyValue('outline-style')).toBe('')
	})

	it('hides the outline until the element loses focus where the browser ignores the option', () => {
		const stub = stubFocus(false)
		restore = stub.restore
		const element = row()

		focusWithoutRing(element)

		expect(document.activeElement).toBe(element)
		expect(element.hasAttribute('data-focus-ring-hidden')).toBe(true)
		expect(element.style.getPropertyValue('outline-style')).toBe('none')

		element.blur()

		expect(element.hasAttribute('data-focus-ring-hidden')).toBe(false)
		expect(element.style.getPropertyValue('outline-style')).toBe('')
	})

	it('restores an inline outline the element had before', () => {
		restore = stubFocus(false).restore
		const element = row()
		element.style.setProperty('outline-style', 'dotted')

		focusWithoutRing(element)
		expect(element.style.getPropertyValue('outline-style')).toBe('none')

		element.blur()
		expect(element.style.getPropertyValue('outline-style')).toBe('dotted')
	})

	it('detects the support once and skips the options object afterwards', () => {
		const stub = stubFocus(false)
		restore = stub.restore
		const first = row()
		const second = row()

		focusWithoutRing(first)
		focusWithoutRing(second)

		expect(stub.spy.mock.calls[0]![0]).toBeDefined()
		expect(stub.spy.mock.calls[1]![0]).toBeUndefined()
		expect(first.hasAttribute('data-focus-ring-hidden')).toBe(false)
		expect(second.hasAttribute('data-focus-ring-hidden')).toBe(true)
	})

	it('keeps the outline hidden when the focused element is focused again', () => {
		restore = stubFocus(false).restore
		const element = row()

		focusWithoutRing(element)
		focusWithoutRing(element)
		expect(element.style.getPropertyValue('outline-style')).toBe('none')

		element.blur()
		expect(element.style.getPropertyValue('outline-style')).toBe('')
		expect(element.hasAttribute('data-focus-ring-hidden')).toBe(false)
	})
})
