// moveListFocus moves the focus between the rows of a list. A list is one tab
// stop, the selected row or the first row, so that Tab moves past the list.
export function moveListFocus(event: KeyboardEvent): void {
	if (event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return
	const row = event.currentTarget as HTMLElement,
		list = row.closest("[data-list]")
	if (!list) return
	const rows = Array.from(list.querySelectorAll<HTMLElement>("[data-list-item]")),
		index = rows.indexOf(row)
	let nextRow: HTMLElement | undefined
	if (event.key === "ArrowDown") nextRow = rows[index + 1]
	else if (event.key === "ArrowUp") nextRow = rows[index - 1]
	else if (event.key === "Home") nextRow = rows[0]
	else if (event.key === "End") nextRow = rows.at(-1)
	else return
	event.preventDefault()
	nextRow?.focus()
}

// moveTabFocus moves the focus between the tabs of a row marked with
// data-tab-row. Each tab stays a tab stop, and Enter opens it.
export function moveTabFocus(event: KeyboardEvent): void {
	if (event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return
	const tab = event.currentTarget as HTMLElement,
		row = tab.closest("[data-tab-row]")
	if (!row) return
	const tabs = Array.from(row.querySelectorAll<HTMLElement>("button:not(:disabled)")),
		index = tabs.indexOf(tab)
	let nextTab: HTMLElement | undefined
	if (event.key === "ArrowRight") nextTab = tabs[(index + 1) % tabs.length]
	else if (event.key === "ArrowLeft")
		nextTab = tabs[(index - 1 + tabs.length) % tabs.length]
	else if (event.key === "Home") nextTab = tabs[0]
	else if (event.key === "End") nextTab = tabs.at(-1)
	else return
	event.preventDefault()
	nextTab?.focus()
}

export function isMoveShortcut(event: KeyboardEvent): boolean {
	return (
		(event.ctrlKey || event.metaKey) &&
		event.shiftKey &&
		(event.key === "ArrowUp" || event.key === "ArrowDown")
	)
}
