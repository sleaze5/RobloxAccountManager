// A control that disables itself while its action runs drops the focus to the
// page, because the WebView blurs a focused control that becomes disabled.
// returnFocusToReenabledControls gives the focus back when the control is
// enabled again, unless the focus moved on in the meantime, such as into a
// dialog that the action opened.
export function returnFocusToReenabledControls(): () => void {
	let observer: MutationObserver | null = null
	const stopObserving = () => {
		observer?.disconnect()
		observer = null
	}
	const handleFocusOut = (event: FocusEvent) => {
		const control = event.target
		if (
			event.relatedTarget !== null ||
			!(
				control instanceof HTMLButtonElement ||
				control instanceof HTMLInputElement ||
				control instanceof HTMLTextAreaElement ||
				control instanceof HTMLSelectElement
			) ||
			!control.disabled
		) {
			return
		}
		stopObserving()
		observer = new MutationObserver(() => {
			if (control.disabled) return
			stopObserving()
			if (
				control.isConnected &&
				document.activeElement === document.body &&
				control.getClientRects().length > 0
			) {
				control.focus({ preventScroll: true })
			}
		})
		observer.observe(control, { attributeFilter: ["disabled"] })
	}
	document.addEventListener("focusout", handleFocusOut)
	return () => {
		stopObserving()
		document.removeEventListener("focusout", handleFocusOut)
	}
}
