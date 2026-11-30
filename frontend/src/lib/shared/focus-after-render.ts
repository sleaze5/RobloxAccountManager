import { tick } from "svelte"

// focusAfterRender focuses the element that the selector names once the
// pending state changes show, such as a field of a page that is opening. Pages
// that are not open stay in the document, hidden, so it skips hidden matches.
export async function focusAfterRender(selector: string): Promise<void> {
	await tick()
	Array.from(document.querySelectorAll<HTMLElement>(selector))
		.find((element) => element.getClientRects().length > 0)
		?.focus()
}
