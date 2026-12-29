<script lang="ts">
	import { fromAction } from "svelte/attachments"
	import { tick } from "svelte"
	import type { AccountStore } from "../accounts/account-store.svelte"
	import type { GamePlace } from "../backend/bridge"
	import GameIcon from "../games/GameIcon.svelte"
	import { getGamesStore } from "../games/games-store.svelte"
	import { indexPlaces, matchPlaces } from "../games/place-match"
	import { liftToTopLayer, menuIn, menuOut } from "../shared/transitions"

	const maxMenuHeight = 238

	let { store }: { store: AccountStore } = $props()
	const games = getGamesStore(),
		listID = $props.id()
	let input = $state<HTMLInputElement>(),
		list = $state<HTMLDivElement>(),
		open = $state(false),
		active = $state(0),
		navigated = $state(false),
		listStyle = $state("")
	const bookmarks = $derived(indexPlaces(games.bookmarks)),
		suggestions = $derived(matchPlaces(bookmarks, store.launchInput.placeId)),
		shown = $derived(
			open && (suggestions.length > 0 || !store.launchInput.placeId.trim()),
		),
		activeIndex = $derived(Math.min(active, suggestions.length - 1))

	function position(): void {
		const bounds = input?.getBoundingClientRect()
		if (!bounds) return
		const width = Math.min(Math.max(bounds.width, 280), window.innerWidth - 24),
			left = Math.max(12, Math.min(bounds.left, window.innerWidth - width - 12)),
			below = window.innerHeight - bounds.bottom - 12,
			above = bounds.top - 12,
			opensUp = below < maxMenuHeight && above > below,
			edge = opensUp
				? `bottom: ${window.innerHeight - bounds.top + 4}px;`
				: `top: ${bounds.bottom + 4}px;`
		listStyle = `${edge} left: ${left}px; width: ${width}px; --place-menu-space: ${Math.max(28, Math.min(240, opensUp ? above : below))}px; --menu-origin: ${opensUp ? "bottom" : "top"} left;`
	}

	function accept(place: GamePlace | undefined): void {
		if (!place) return
		store.launchInput.placeId = String(place.placeId)
		open = false
	}

	function showSuggestions(): void {
		active = 0
		navigated = false
		open = true
		position()
		void tick().then(() => {
			if (list) list.scrollTop = 0
			return undefined
		})
	}

	function handleKeydown(event: KeyboardEvent): void {
		if (
			event.ctrlKey &&
			!event.altKey &&
			!event.metaKey &&
			event.code === "Space"
		) {
			event.preventDefault()
			showSuggestions()
			return
		}
		if (!shown) return
		if (event.key === "Escape") {
			event.preventDefault()
			event.stopPropagation()
			open = false
			return
		}
		if (suggestions.length === 0) return
		switch (event.key) {
			case "ArrowDown":
			case "ArrowUp":
				event.preventDefault()
				navigated = true
				active =
					(activeIndex +
						(event.key === "ArrowDown" ? 1 : -1) +
						suggestions.length) %
					suggestions.length
				void tick().then(() =>
					(
						list?.children[activeIndex] as HTMLElement | undefined
					)?.scrollIntoView({
						block: "nearest",
					}),
				)
				break
			case "Tab":
				if (event.shiftKey) {
					open = false
					return
				}
				event.preventDefault()
				accept(suggestions[activeIndex])
				break
			case "Enter":
				if (!navigated) return
				event.preventDefault()
				accept(suggestions[activeIndex])
				break
		}
	}
</script>

<svelte:window
	onresize={() => (open = false)}
	onclick={(event) => {
		if (
			open &&
			event.target instanceof Node &&
			event.target !== input &&
			!list?.contains(event.target)
		)
			open = false
	}}
	onfocusin={(event) => {
		if (
			open &&
			event.target instanceof Node &&
			event.target !== input &&
			!list?.contains(event.target)
		)
			open = false
	}}
	onscrollcapture={(event) => {
		if (open && !(event.target instanceof Node && list?.contains(event.target)))
			open = false
	}} />

<label class="w-44 shrink-0"
	><span class="mb-1 block text-xs text-fg-muted">Place ID</span>
	<input
		class="field font-mono text-2xs"
		bind:this={input}
		bind:value={store.launchInput.placeId}
		data-place-input
		type="text"
		placeholder="ID or bookmark"
		role="combobox"
		autocomplete="off"
		spellcheck="false"
		aria-autocomplete="list"
		aria-keyshortcuts="Control+Space"
		aria-expanded={shown}
		aria-controls={shown ? listID : undefined}
		aria-activedescendant={shown && suggestions.length
			? `${listID}-${activeIndex}`
			: undefined}
		disabled={store.launching}
		oninput={showSuggestions}
		onkeydown={handleKeydown} />
</label>
{#if shown}
	<div
		class="flex max-h-(--place-menu-space) flex-col overflow-hidden rounded-xl border border-line-strong bg-overlay shadow-menu"
		{@attach fromAction(liftToTopLayer)}
		id={listID}
		role="listbox"
		aria-label="Bookmarks"
		style={listStyle}
		in:menuIn
		out:menuOut>
		<div class="flex min-h-0 flex-col gap-0.5 overflow-y-auto p-1" bind:this={list}>
			{#each suggestions as place, index (place.placeId)}
				<div
					class="flex min-h-11 shrink-0 cursor-pointer items-center gap-2 rounded-md py-1 pr-2 pl-1 text-xs font-semibold text-fg-muted aria-selected:bg-hover aria-selected:text-fg"
					id={`${listID}-${index}`}
					role="option"
					tabindex="-1"
					aria-selected={index === activeIndex}
					onmousemove={() => (active = index)}
					onmousedown={(event) => {
						event.preventDefault()
						accept(place)
					}}>
					<GameIcon url={place.iconUrl} size="sm" />
					<span class="flex min-w-0 flex-1 flex-col">
						<span class="truncate">{place.nickname || place.name}</span>
						<small class="font-mono text-2xs font-normal text-fg-faint"
							>{place.placeId}</small>
					</span>
					{#if index === activeIndex}<kbd
							class="rounded-sm border border-line-strong px-1 py-0.5 font-mono text-2xs leading-none font-medium text-fg-faint"
							>Tab</kbd
						>{/if}
				</div>
			{:else}
				<div class="p-2 text-xs text-fg-muted" role="status">
					{games.loadingBookmarks
						? "Loading bookmarks…"
						: games.bookmarksLoaded
							? "No bookmarks yet"
							: "Bookmarks unavailable"}
				</div>
			{/each}
		</div>
	</div>
{/if}
