// Fork: moves focus to an element without the keyboard focus ring, for a focus
// move that follows a mouse action (a Ctrl/Cmd or Shift click that selects a row).
//
// `focus({focusVisible: false})` does that in current browsers. Older ones, such as
// Chrome 128 (the last release for macOS 10.15), ignore the option and draw the ring.
// Whether the browser knows the option is seen once, by whether it reads it. Where it
// does not, the element gets an inline `outline-style: none` until it loses focus, which is
// when a current browser would draw the ring again too. The inline style goes through
// the CSSOM, which a Content-Security-Policy without 'unsafe-inline' still allows.

let supportsFocusVisible: boolean | undefined

export function focusWithoutRing(element: HTMLElement) {
	if (supportsFocusVisible === false) {
		element.focus()
		hideRingUntilBlur(element)
		return
	}

	let read = false
	element.focus({
		get focusVisible() {
			read = true
			return false
		},
	})
	if (supportsFocusVisible === undefined) {
		supportsFocusVisible = read
	}
	if (!read) {
		hideRingUntilBlur(element)
	}
}

const HIDDEN_ATTRIBUTE = 'data-focus-ring-hidden'

function hideRingUntilBlur(element: HTMLElement) {
	if (document.activeElement !== element || element.hasAttribute(HIDDEN_ATTRIBUTE)) {
		return
	}
	const previous = element.style.getPropertyValue('outline-style')
	const previousPriority = element.style.getPropertyPriority('outline-style')
	element.setAttribute(HIDDEN_ATTRIBUTE, '')
	element.style.setProperty('outline-style', 'none')
	element.addEventListener('blur', () => {
		element.removeAttribute(HIDDEN_ATTRIBUTE)
		if (previous) {
			element.style.setProperty('outline-style', previous, previousPriority)
		} else {
			element.style.removeProperty('outline-style')
		}
	}, {once: true})
}

export function __resetFocusVisibleSupportForTest() {
	supportsFocusVisible = undefined
}
