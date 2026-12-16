import {
	computePosition as floatingComputePosition,
	platform,
	type ComputePositionConfig,
	type Platform,
	type ReferenceElement,
} from '@floating-ui/dom'

// Older Chromium releases (seen in Chrome 128, the last release for macOS 10.15)
// make an element with `container-type` the containing block of its
// `position: fixed` descendants, as the first container queries spec did. Current
// browsers do not, and Floating UI follows them: it places a fixed popup in
// viewport coordinates, which an old browser then adds to the container's offset,
// so the popup lands off screen (the assignee search results, for example, sit
// inside two containers). When the browser has that behaviour, the nearest
// container is reported as the offset parent of a fixed popup and Floating UI
// computes coordinates relative to it.

let containerTrapsFixed: boolean | undefined

function detectContainerTrapsFixed(): boolean {
	if (containerTrapsFixed !== undefined) {
		return containerTrapsFixed
	}
	if (typeof document === 'undefined' || !document.body || typeof CSS === 'undefined' || !CSS.supports('container-type', 'inline-size')) {
		containerTrapsFixed = false
		return containerTrapsFixed
	}
	const container = document.createElement('div')
	const probe = document.createElement('div')
	container.style.cssText = 'position:fixed;left:37px;top:41px;width:10px;height:10px;container-type:inline-size;visibility:hidden;pointer-events:none'
	probe.style.cssText = 'position:fixed;left:0;top:0;width:1px;height:1px'
	container.appendChild(probe)
	document.body.appendChild(container)
	const rect = probe.getBoundingClientRect()
	container.remove()
	containerTrapsFixed = Math.abs(rect.left) > 1 || Math.abs(rect.top) > 1
	return containerTrapsFixed
}

// The properties that make an element a containing block for fixed descendants in
// every browser. When one of them comes first, Floating UI's own lookup is right.
function isRegularContainingBlock(css: CSSStyleDeclaration): boolean {
	return css.transform !== 'none'
		|| css.perspective !== 'none'
		|| css.filter !== 'none'
		|| /paint|layout|strict|content/.test(css.contain || '')
		|| /transform|perspective|filter/.test(css.willChange || '')
}

// A popover or modal dialog lives in the top layer, where no ancestor is its
// containing block, so the default lookup is right for it.
function isTopLayer(element: Element): boolean {
	try {
		return element.matches(':popover-open, :modal')
	} catch {
		return false
	}
}

// Built on first use: the default platform is only read in a browser that needs it.
let containerAwarePlatform: Platform | undefined

function getContainerAwarePlatform(): Platform {
	containerAwarePlatform ??= {
		...platform,
		async getOffsetParent(element, polyfill) {
			if (element instanceof HTMLElement && !isTopLayer(element) && getComputedStyle(element).position === 'fixed') {
				let node = element.parentElement
				while (node && node !== document.body && node !== document.documentElement) {
					const css = getComputedStyle(node)
					if (isRegularContainingBlock(css)) {
						break
					}
					if (css.containerType && css.containerType !== 'normal') {
						return node
					}
					node = node.parentElement
				}
			}
			return platform.getOffsetParent!(element, polyfill)
		},
	}
	return containerAwarePlatform
}

export function computePosition(
	reference: ReferenceElement,
	floating: HTMLElement,
	options?: Partial<ComputePositionConfig>,
) {
	return floatingComputePosition(
		reference,
		floating,
		detectContainerTrapsFixed() ? {...options, platform: getContainerAwarePlatform()} : options,
	)
}
