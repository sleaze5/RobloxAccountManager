<script lang="ts">
	import pauseIcon from "@phosphor-icons/core/regular/pause.svg?raw"
	import musicNotesIcon from "@phosphor-icons/core/regular/music-notes.svg?raw"
	import speakerHighIcon from "@phosphor-icons/core/regular/speaker-high.svg?raw"
	import { notifyErrors } from "../notifications/error-notifications.svelte"
	import { accountBackend } from "../backend/bridge"
	import type { GameSong } from "../backend/bridge"
	import { formatClock } from "../shared/duration"
	import ItemTile from "../shared/ItemTile.svelte"
	import type { ItemTileBadge } from "../shared/ItemTile.svelte"
	import TileCarousel from "../shared/TileCarousel.svelte"

	// GameSongs shows the songs that Roblox ranks highest in a game, as the
	// game page on Roblox shows them, and plays a song when its tile is
	// pressed. A game without songs shows nothing.
	let {
		universeId,
		gameName,
		accountId,
		refreshCount,
	}: {
		universeId: number
		gameName: string
		// accountId is the account that downloads the songs, because Roblox
		// serves audio only to a signed-in account.
		accountId: number
		// refreshCount changes when the game details refresh, which reads the
		// songs again.
		refreshCount: number
	} = $props()

	const headingId = $props.id()
	let songs = $state.raw<GameSong[]>([]),
		audio = $state<HTMLAudioElement>(),
		playingSongAssetId = $state(0),
		isPaused = $state(true),
		playError = $state("")

	// Another game or account stops the song.
	$effect(() => {
		void universeId
		void accountId
		return stopSong
	})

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

	function stopSong(): void {
		audio?.pause()
		audio?.removeAttribute("src")
		playingSongAssetId = 0
	}

	function toggleSong(song: GameSong): void {
		if (!audio) return
		playError = ""
		if (playingSongAssetId !== song.assetId) {
			playingSongAssetId = song.assetId
			audio.src = `/game-songs/${accountId}/${song.assetId}`
		} else if (!audio.paused) {
			audio.pause()
			return
		}
		void playSong(audio)
	}

	async function playSong(player: HTMLAudioElement): Promise<void> {
		try {
			await player.play()
		} catch (error) {
			// Another song or a pause interrupts the start, which is no failure.
			if (error instanceof DOMException && error.name === "AbortError") return
			failSong()
		}
	}

	function failSong(): void {
		playError = "Could not play the song. Try again."
		playingSongAssetId = 0
	}

	function songBadges(song: GameSong): ItemTileBadge[] {
		if (song.assetId !== playingSongAssetId) return []
		return [
			isPaused
				? { label: "Paused", icon: pauseIcon, tone: "text-fg-muted" }
				: { label: "Playing", icon: speakerHighIcon, tone: "text-fg" },
		]
	}

	function songAction(song: GameSong): string {
		if (accountId <= 0) return "Select an account to play songs"
		return song.assetId === playingSongAssetId && !isPaused
			? "Pause song"
			: "Play song"
	}

	notifyErrors("Song not played", () => playError)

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
						badges={songBadges(song)}
						isDisabled={accountId <= 0}
						actionLabel={songAction(song)}
						onOpen={() => toggleSong(song)} />
				</li>
			{/each}
		</TileCarousel>
	</div>
{/if}

<audio
	bind:this={audio}
	preload="none"
	onplay={() => (isPaused = false)}
	onpause={() => (isPaused = true)}
	onended={() => (playingSongAssetId = 0)}
	onerror={() => {
		if (playingSongAssetId) failSong()
	}}></audio>
