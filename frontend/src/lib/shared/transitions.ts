import { type AnimationConfig, flip } from "svelte/animate"
import type { EasingFunction, TransitionConfig } from "svelte/transition"
import { reducedMotion } from "./motion"

interface MotionOptions {
	duration: number
	easing: EasingFunction
	x?: number
	y?: number
	scale?: number
	origin?: string
}

const sharp = cubicBezier(0.16, 1, 0.3, 1),
	standard = cubicBezier(0.4, 0, 0.2, 1)

function motion({
	duration,
	easing,
	x = 0,
	y = 0,
	scale = 1,
	origin = "center",
}: MotionOptions): TransitionConfig {
	if (reducedMotion())
		return { css: (progress) => `opacity: ${progress};`, duration, easing }
	return {
		css: (progress, remaining) =>
			`opacity: ${progress}; transform: translate(${remaining * x}px, ${remaining * y}px) scale(${scale + (1 - scale) * progress}); transform-origin: ${origin};`,
		duration,
		easing,
	}
}

export function menuIn(node: Element): TransitionConfig {
	const distance = tokenNumber(node, "--motion-distance", 2)
	return motion({
		duration: tokenNumber(node, "--duration-fast", 100),
		easing: sharp,
		origin:
			getComputedStyle(node).getPropertyValue("--menu-origin").trim() ||
			"top right",
		scale: tokenNumber(node, "--motion-scale", 0.99),
		y: distance,
	})
}

export function menuOut(node: Element): TransitionConfig {
	const distance = tokenNumber(node, "--motion-distance", 2)
	return motion({
		duration: tokenNumber(node, "--duration-exit", 75),
		easing: standard,
		origin:
			getComputedStyle(node).getPropertyValue("--menu-origin").trim() ||
			"top right",
		scale: tokenNumber(node, "--motion-scale", 0.99),
		y: distance / 2,
	})
}

export function modalBackdropIn(node: Element): TransitionConfig {
	return motion({
		duration: tokenNumber(node, "--duration-enter", 150),
		easing: sharp,
	})
}

export function modalBackdropOut(node: Element): TransitionConfig {
	return motion({
		duration: tokenNumber(node, "--duration-exit", 75),
		easing: standard,
	})
}

export function modalCardIn(node: Element): TransitionConfig {
	return motion({
		duration: tokenNumber(node, "--duration-enter", 150),
		easing: sharp,
		scale: tokenNumber(node, "--motion-scale", 0.99),
		y: tokenNumber(node, "--motion-distance", 2),
	})
}

export function modalCardOut(node: Element): TransitionConfig {
	const distance = tokenNumber(node, "--motion-distance", 2)
	return motion({
		duration: tokenNumber(node, "--duration-exit", 75),
		easing: standard,
		scale: tokenNumber(node, "--motion-scale", 0.99),
		y: distance / 2,
	})
}

export function tooltipIn(
	node: Element,
	{ instant = false }: { instant?: boolean } = {},
): TransitionConfig {
	return motion({
		duration: instant ? 0 : tokenNumber(node, "--duration-fast", 100),
		easing: sharp,
		scale: tokenNumber(node, "--motion-scale", 0.99),
		y: tokenNumber(node, "--motion-distance", 2),
	})
}

export function tooltipOut(node: Element): TransitionConfig {
	const distance = tokenNumber(node, "--motion-distance", 2)
	return motion({
		duration: tokenNumber(node, "--duration-instant", 75),
		easing: standard,
		scale: tokenNumber(node, "--motion-scale", 0.99),
		y: distance / 2,
	})
}

export function snackbarIn(node: Element): TransitionConfig {
	return motion({
		duration: tokenNumber(node, "--duration-enter", 150),
		easing: sharp,
		scale: tokenNumber(node, "--motion-scale", 0.99),
		y: tokenNumber(node, "--motion-distance", 2),
	})
}

export function snackbarOut(node: Element): TransitionConfig {
	return motion({
		duration: tokenNumber(node, "--duration-exit", 75),
		easing: standard,
		scale: tokenNumber(node, "--motion-scale", 0.99),
		y: tokenNumber(node, "--motion-distance", 2) / 2,
	})
}

export function toastMove(
	node: Element,
	positions: { from: DOMRect; to: DOMRect },
): AnimationConfig {
	return flip(node, positions, {
		duration: reducedMotion() ? 0 : tokenNumber(node, "--duration-enter", 150),
		easing: standard,
	})
}

export function replayValidationNudge(element: HTMLElement | undefined): void {
	if (!element || reducedMotion()) {
		return
	}
	element.getAnimations().forEach((animation) => {
		animation.cancel()
	})
	element.animate(
		[
			{ transform: "translateX(0)" },
			{ offset: 0.35, transform: "translateX(-2px)" },
			{ offset: 0.7, transform: "translateX(2px)" },
			{ transform: "translateX(0)" },
		],
		{
			duration: tokenNumber(element, "--duration-enter", 150),
			easing: "cubic-bezier(0.4, 0, 0.2, 1)",
		},
	)
}

const menuEdge = 8,
	menuGap = 4

type MenuAlign = "start" | "center" | "end"

export function liftToTopLayer(node: HTMLElement): void {
	if (typeof node.showPopover !== "function" || node.matches(":popover-open")) {
		return
	}
	node.popover = "manual"
	node.showPopover()
}

// A menu closes as soon as one of its items opens a dialog, so the dialog
// returns the focus to the control that opened the menu instead.
const triggerByMenu = new WeakMap<Element, HTMLElement>()

export function registerMenuTrigger(menu: Element, trigger: Element | null): void {
	if (trigger instanceof HTMLElement) triggerByMenu.set(menu, trigger)
}

function getFocusReturnTarget(focused: HTMLElement | null): HTMLElement | null {
	let menu = focused?.closest('[role="menu"], .menu')
	while (menu && !triggerByMenu.has(menu)) {
		menu = menu.parentElement?.closest('[role="menu"], .menu')
	}
	return (menu && triggerByMenu.get(menu)) ?? focused
}

export function focusMenuItemForKey(event: KeyboardEvent, items: HTMLElement[]): void {
	const current = items.indexOf(document.activeElement as HTMLElement)
	let next: number
	switch (event.key) {
		case "ArrowDown":
			next = (current + 1) % items.length
			break
		case "ArrowUp":
			next = (current - 1 + items.length) % items.length
			break
		case "Home":
			next = 0
			break
		case "End":
			next = items.length - 1
			break
		default:
			return
	}
	event.preventDefault()
	items[next]?.focus()
}

export function menuKeyboard(node: HTMLElement): { destroy: () => void } {
	const previousFocus = document.activeElement,
		items = () =>
			Array.from(
				node.querySelectorAll<HTMLButtonElement>("button:not(:disabled)"),
			).filter((button) => button.checkVisibility({ visibilityProperty: true })),
		handleKeydown = (event: KeyboardEvent) => {
			// Tab also returns the focus, so that the key moves on from the
			// trigger while the host closes the menu.
			if (event.key === "Escape" || event.key === "Tab") {
				if (previousFocus instanceof HTMLElement && previousFocus.isConnected) {
					previousFocus.focus({ preventScroll: true })
				}
				return
			}
			focusMenuItemForKey(event, items())
		}
	registerMenuTrigger(node, previousFocus)
	// A menu whose items are all disabled while it loads takes focus itself, so
	// the keyboard still reaches it.
	const initialFocus = items()[0] ?? node
	initialFocus.focus({ preventScroll: true })
	node.addEventListener("keydown", handleKeydown)
	return {
		destroy: () => {
			node.removeEventListener("keydown", handleKeydown)
			// An item that disables itself while its action runs drops the focus
			// to the page, so the focus also returns from there.
			if (
				(node.contains(document.activeElement) ||
					document.activeElement === document.body) &&
				previousFocus instanceof HTMLElement &&
				previousFocus.isConnected
			) {
				previousFocus.focus({ preventScroll: true })
			}
		},
	}
}

export function floatMenu(
	node: HTMLElement,
	options: { anchor: Element | undefined; align?: MenuAlign },
): { update: (next: typeof options) => void; destroy: () => void } {
	let current = options
	const place = () => {
		if (current.anchor?.isConnected) {
			placeMenuAtAnchor(node, current.anchor, current.align)
		}
	}
	place()
	window.addEventListener("resize", place)
	return {
		update: (next) => {
			current = next
			place()
		},
		destroy: () => {
			window.removeEventListener("resize", place)
		},
	}
}

// menuPointFor returns where a menu opens: at the pointer for a right click, or
// under the trigger for a keyboard or button press.
export function menuPointFor(
	event: MouseEvent | KeyboardEvent,
	offsetBelowTriggerPixels: number,
): { x: number; y: number } {
	if (event instanceof MouseEvent && event.type === "contextmenu") {
		return { x: event.clientX, y: event.clientY }
	}
	const bounds = (event.currentTarget as HTMLElement).getBoundingClientRect()
	return { x: bounds.left, y: bounds.bottom + offsetBelowTriggerPixels }
}

export function floatMenuAtPoint(
	node: HTMLElement,
	point: { x: number; y: number },
): { update: (next: { x: number; y: number }) => void; destroy: () => void } {
	let current = point
	const place = () => {
		placeMenuAtPoint(node, current)
	}
	place()
	window.addEventListener("resize", place)
	return {
		update: (next) => {
			current = next
			place()
		},
		destroy: () => {
			window.removeEventListener("resize", place)
		},
	}
}

export function placeMenuAtPoint(
	node: HTMLElement,
	point: { x: number; y: number },
): { x: number; y: number } {
	liftToTopLayer(node)
	const x = Math.max(
			menuEdge,
			Math.min(point.x, window.innerWidth - node.offsetWidth - menuEdge),
		),
		y = Math.max(
			menuTop(),
			Math.min(point.y, window.innerHeight - node.offsetHeight - menuEdge),
		)
	setMenuPosition(
		node,
		x,
		y,
		`${y < point.y ? "bottom" : "top"} ${x < point.x ? "right" : "left"}`,
	)
	return { x, y }
}

export function placeMenuAtAnchor(
	node: HTMLElement,
	anchor: Element,
	align: MenuAlign = "end",
): void {
	liftToTopLayer(node)
	const bounds = anchor.getBoundingClientRect(),
		opensUp =
			bounds.bottom + menuGap + node.offsetHeight > window.innerHeight - menuEdge,
		preferredX =
			align === "start"
				? bounds.left
				: align === "center"
					? bounds.left + bounds.width / 2 - node.offsetWidth / 2
					: bounds.right - node.offsetWidth,
		x = Math.max(
			menuEdge,
			Math.min(preferredX, window.innerWidth - node.offsetWidth - menuEdge),
		),
		y = Math.max(
			menuTop(),
			opensUp
				? bounds.top - node.offsetHeight - menuGap
				: bounds.bottom + menuGap,
		)
	setMenuPosition(
		node,
		x,
		y,
		`${opensUp ? "bottom" : "top"} ${align === "start" ? "left" : align === "center" ? "center" : "right"}`,
	)
}

function menuTop(): number {
	const titleBar = document.querySelector("[data-window-titlebar]")
	return (titleBar?.getBoundingClientRect().bottom ?? 0) + menuGap
}

function setMenuPosition(
	node: HTMLElement,
	x: number,
	y: number,
	origin: string,
): void {
	node.style.left = `${x}px`
	node.style.top = `${y}px`
	node.style.setProperty("--menu-origin", origin)
}

function tokenNumber(node: Element, token: string, fallback: number): number {
	const parsedToken = Number.parseFloat(
		getComputedStyle(node).getPropertyValue(token),
	)
	return Number.isFinite(parsedToken) ? parsedToken : fallback
}

// The open dialogs, the topmost last, and the control that each returns the
// focus to when it closes.
const openModals: HTMLElement[] = []
const returnTargetByModal = new WeakMap<HTMLElement, HTMLElement | null>()

export function modalFocus(node: HTMLElement): { destroy: () => void } {
	const focused =
			document.activeElement instanceof HTMLElement
				? document.activeElement
				: null,
		previous = getFocusReturnTarget(focused),
		// A dialog that another dialog opens, such as the lock screen after Lock
		// vault, returns the focus to that dialog's trigger when the first dialog
		// is gone.
		parentModal = openModals.find((modal) => modal.contains(focused)),
		fallback = parentModal ? (returnTargetByModal.get(parentModal) ?? null) : null,
		focusableSelector =
			'button:not(:disabled), input:not(:disabled), textarea:not(:disabled), select:not(:disabled), [tabindex]:not([tabindex="-1"])',
		fieldSelector =
			'input:not(:disabled):not([type="checkbox"], [type="radio"], [type="hidden"]), textarea:not(:disabled)'

	queueMicrotask(() => {
		if (node.contains(document.activeElement)) return
		const target =
			node.querySelector<HTMLElement>(fieldSelector) ??
			node.querySelector<HTMLElement>(focusableSelector)
		target?.focus()
	})

	const trapFocus = (event: KeyboardEvent) => {
		if (event.key !== "Tab") {
			return
		}
		const focusable = Array.from(
			node.querySelectorAll<HTMLElement>(focusableSelector),
		).filter((element) => element.getClientRects().length > 0)
		if (focusable.length === 0) {
			event.preventDefault()
			return
		}

		const first = focusable[0],
			last = focusable.at(-1)
		if (event.shiftKey && document.activeElement === first) {
			event.preventDefault()
			last?.focus()
		} else if (!event.shiftKey && document.activeElement === last) {
			event.preventDefault()
			first?.focus()
		}
	}

	// A control that disables itself while its action runs drops the focus out
	// of the dialog, so Tab brings it back instead of reaching the page behind.
	const returnFocusToDialog = (event: KeyboardEvent) => {
		if (
			event.key !== "Tab" ||
			openModals.at(-1) !== node ||
			node.contains(document.activeElement)
		) {
			return
		}
		const focusable = Array.from(
			node.querySelectorAll<HTMLElement>(focusableSelector),
		).filter((element) => element.getClientRects().length > 0)
		event.preventDefault()
		;(event.shiftKey ? focusable.at(-1) : focusable[0])?.focus()
	}

	openModals.push(node)
	returnTargetByModal.set(node, previous?.isConnected ? previous : fallback)
	node.addEventListener("keydown", trapFocus)
	document.addEventListener("keydown", returnFocusToDialog, true)
	return {
		destroy: () => {
			node.removeEventListener("keydown", trapFocus)
			document.removeEventListener("keydown", returnFocusToDialog, true)
			openModals.splice(openModals.indexOf(node), 1)
			if (previous?.isConnected) {
				previous.focus()
			} else if (fallback?.isConnected) {
				fallback.focus()
			}
		},
	}
}

function cubicBezier(x1: number, y1: number, x2: number, y2: number): EasingFunction {
	const sample = (
			firstControl: number,
			secondControl: number,
			curveParameter: number,
		) =>
			((1 - 3 * secondControl + 3 * firstControl) * curveParameter +
				(3 * secondControl - 6 * firstControl)) *
				curveParameter *
				curveParameter +
			3 * firstControl * curveParameter,
		derivative = (
			firstControl: number,
			secondControl: number,
			curveParameter: number,
		) =>
			3 *
				(1 - 3 * secondControl + 3 * firstControl) *
				curveParameter *
				curveParameter +
			2 * (3 * secondControl - 6 * firstControl) * curveParameter +
			3 * firstControl

	return (elapsedFraction) => {
		let curveParameter = elapsedFraction
		for (let iteration = 0; iteration < 5; iteration += 1) {
			const slope = derivative(x1, x2, curveParameter)
			if (Math.abs(slope) < 1e-6) {
				break
			}
			curveParameter -= (sample(x1, x2, curveParameter) - elapsedFraction) / slope
		}
		return sample(y1, y2, Math.min(1, Math.max(0, curveParameter)))
	}
}
