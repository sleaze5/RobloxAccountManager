<script lang="ts">
	import { fromAction } from "svelte/attachments"
	import type {
		AccountContextMenu,
		WorkspaceState,
	} from "../layout/workspace-state.svelte"
	import {
		menuIn,
		menuKeyboard,
		menuOut,
		placeMenuAtAnchor,
		placeMenuAtPoint,
	} from "../shared/transitions"
	import AccountActionsMenu from "./AccountActionsMenu.svelte"
	import MultiAccountActionsMenu from "./MultiAccountActionsMenu.svelte"
	import type { AccountStore } from "./account-store.svelte"

	let {
		store,
		workspace,
		menu,
		onManageTags,
		onRemove,
		onRenewCookie,
		onBrowser,
	}: {
		store: AccountStore
		workspace: WorkspaceState
		menu: AccountContextMenu
		onManageTags: (accountId: number | null) => void
		onRemove: (accountId: number) => void
		onRenewCookie: (accountId: number) => void
		onBrowser: (accountId: number, pageUrl: string) => void
	} = $props()

	function positionMenu(node: HTMLElement, position: AccountContextMenu) {
		let current = position
		const place = () => {
			let x: number
			if (current.anchor?.isConnected) {
				placeMenuAtAnchor(node, current.anchor, "start")
				x = node.getBoundingClientRect().left
			} else x = placeMenuAtPoint(node, current).x
			current.submenuLeft = x + node.offsetWidth * 2 + 12 > window.innerWidth
		}
		place()
		window.addEventListener("resize", place)
		return {
			update(next: AccountContextMenu) {
				current = next
				place()
			},
			destroy() {
				window.removeEventListener("resize", place)
			},
		}
	}
</script>

<div
	class="fixed menu"
	role="menu"
	aria-label={store.multipleSelected ? "Selected account actions" : "Account actions"}
	tabindex="-1"
	data-account-menu
	{@attach fromAction(positionMenu, () => menu)}
	{@attach fromAction(menuKeyboard)}
	in:menuIn
	out:menuOut>
	{#if store.multipleSelected}
		<MultiAccountActionsMenu
			{store}
			{workspace}
			submenuLeft={menu.submenuLeft}
			onManageTags={() => onManageTags(null)} />
	{:else}
		<AccountActionsMenu
			{store}
			{workspace}
			account={store.selectedAccount}
			submenuLeft={menu.submenuLeft}
			isFromProfile={menu.isFromProfile}
			{onManageTags}
			{onRemove}
			{onRenewCookie}
			{onBrowser} />
	{/if}
</div>
