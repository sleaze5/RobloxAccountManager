<script lang="ts">
	import musicNotesIcon from "@phosphor-icons/core/regular/music-notes.svg?raw"
	import { accountBackend } from "../backend/bridge"
	import type { GameSong } from "../backend/bridge"
	import { formatClock } from "../shared/duration"
	import ItemTile from "../shared/ItemTile.svelte"
	import TileCarousel from "../shared/TileCarousel.svelte"

	// GameSongs shows the songs that Roblox ranks highest in a game, as the
	// game page on Roblox shows them. A game without songs shows nothing.
	let {
		universeId,
		gameName,
		refreshCount,
		onOpenLink,
	}: {
		universeId: number
		gameName: string
		// refreshCount changes when the game details refresh, which reads the
		// songs again.
		refreshCount: number
		onOpenLink: (url: string) => void
	} = $props()

	const headingId = $props.id()
	let songs = $state.raw<GameSong[]>([])

	$effect(() => {
		const requestedUniverseId = universeId
		void refreshCount
		songs = []
		let isCurrent = true
		const request = accountBackend.ListGameSongs(requestedUniverseId)
		void (async () => {
			try {
				const listedSongs = await request
				if (isCurrent) songs = listedSongs ?? []
			} catch {
				// The backend logs the failure. The songs are secondary, so the
				// profile shows the game without them.
			}
		})()
		return () => {
			isCurrent = false
			void request.cancel()
		}
	})

	function songDetail(song: GameSong): string {
		const duration =
			song.durationSeconds > 0 ? formatClock(song.durationSeconds) : ""
		return [song.artist, duration].filter(Boolean).join(" · ")
	}
</script>

{#if songs.length > 0}
	<div class="min-w-0 animate-enter">
		<TileCarousel id={headingId} label={`Top songs in ${gameName}`}>
			{#snippet heading()}
				Top songs<span class="heading-count">{songs.length}</span>
			{/snippet}
			{#each songs as song (song.assetId)}
				<li class="w-36 shrink-0">
					<ItemTile
						name={song.title}
						imageUrl={song.imageUrl}
						fallbackIcon={musicNotesIcon}
						detail={songDetail(song)}
						actionLabel="Open in browser"
						onOpen={() =>
							onOpenLink(
								`https://create.roblox.com/store/asset/${song.assetId}`,
							)} />
				</li>
			{/each}
		</TileCarousel>
	</div>
{/if}
