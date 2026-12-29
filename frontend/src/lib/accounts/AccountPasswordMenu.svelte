<script lang="ts">
	import { fromAction } from "svelte/attachments"
	import floppyDiskIcon from "@phosphor-icons/core/regular/floppy-disk.svg?raw"
	import keyIcon from "@phosphor-icons/core/regular/key.svg?raw"
	import pencilSimpleIcon from "@phosphor-icons/core/regular/pencil-simple.svg?raw"
	import Icon from "../shared/Icon.svelte"
	import MenuItem from "../shared/MenuItem.svelte"
	import {
		focusMenuItemForKey,
		menuIn,
		menuOut,
		placeMenuAtAnchor,
	} from "../shared/transitions"

	let {
		hasSavedPassword,
		onEditSaved,
		onChange,
	}: {
		hasSavedPassword: boolean
		onEditSaved: () => void
		onChange: () => void
	} = $props()
	let open = $state(false),
		trigger = $state<HTMLButtonElement>(),
		menu = $state<HTMLDivElement>()
	const menuId = $props.id()

	function placeMenu(node: HTMLElement): void {
		if (!trigger) return
		placeMenuAtAnchor(node, trigger)
		node.querySelector<HTMLButtonElement>("button")?.focus({ preventScroll: true })
	}

	function close(restoreFocus = false): void {
		open = false
		if (restoreFocus) trigger?.focus({ preventScroll: true })
	}

	function choose(action: () => void): void {
		close(true)
		action()
	}

	function closeOutside(event: Event): void {
		if (
			open &&
			event.target instanceof Node &&
			!menu?.contains(event.target) &&
			!trigger?.contains(event.target)
		) {
			close()
		}
	}

	function handleKeydown(event: KeyboardEvent): void {
		if (event.key === "Escape") {
			event.preventDefault()
			event.stopPropagation()
			close(true)
			return
		}
		if (event.key === "Tab") {
			close()
			return
		}
		focusMenuItemForKey(
			event,
			Array.from(menu?.querySelectorAll<HTMLButtonElement>("button") ?? []),
		)
	}
</script>

<svelte:window
	onpointerdown={closeOutside}
	onscrollcapture={closeOutside}
	onresize={() => close()} />

<button
	class="-my-1 button-ghost-sm self-center"
	type="button"
	bind:this={trigger}
	aria-label="Password options"
	data-tooltip="Password options"
	aria-haspopup="menu"
	aria-expanded={open}
	aria-controls={open ? menuId : undefined}
	onclick={() => (open = !open)}
	onkeydown={(event) => {
		if (event.key === "ArrowDown" || event.key === "ArrowUp") {
			event.preventDefault()
			open = true
		}
	}}>
	<Icon svg={pencilSimpleIcon} size={14} aria-hidden="true" />
</button>

{#if open}
	<div
		class="fixed menu"
		bind:this={menu}
		id={menuId}
		role="menu"
		aria-label="Password options"
		tabindex="-1"
		onkeydown={handleKeydown}
		{@attach fromAction(placeMenu)}
		in:menuIn
		out:menuOut>
		<MenuItem
			label={hasSavedPassword ? "Update saved password" : "Save password"}
			icon={floppyDiskIcon}
			onSelect={() => choose(onEditSaved)} />
		<MenuItem
			label="Change Roblox password"
			icon={keyIcon}
			onSelect={() => choose(onChange)} />
	</div>
{/if}
