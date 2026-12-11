<script lang="ts">
	import circleNotchIcon from "@phosphor-icons/core/regular/circle-notch.svg?raw"
	import clockIcon from "@phosphor-icons/core/regular/clock.svg?raw"
	import globeHemisphereWestIcon from "@phosphor-icons/core/regular/globe-hemisphere-west.svg?raw"
	import hashIcon from "@phosphor-icons/core/regular/hash.svg?raw"
	import linkIcon from "@phosphor-icons/core/regular/link.svg?raw"
	import microphoneStageIcon from "@phosphor-icons/core/regular/microphone-stage.svg?raw"
	import musicNotesIcon from "@phosphor-icons/core/regular/music-notes.svg?raw"
	import pauseIcon from "@phosphor-icons/core/regular/pause.svg?raw"
	import playIcon from "@phosphor-icons/core/regular/play.svg?raw"
	import speakerHighIcon from "@phosphor-icons/core/regular/speaker-high.svg?raw"
	import speakerLowIcon from "@phosphor-icons/core/regular/speaker-low.svg?raw"
	import speakerSlashIcon from "@phosphor-icons/core/regular/speaker-slash.svg?raw"
	import textTIcon from "@phosphor-icons/core/regular/text-t.svg?raw"
	import xIcon from "@phosphor-icons/core/regular/x.svg?raw"
	import type { GameSong } from "../backend/bridge"
	import { notifyErrors } from "../notifications/error-notifications.svelte"
	import { getNotificationCenter } from "../notifications/notification-center.svelte"
	import type { MenuAction } from "../shared/AnchoredActionMenu.svelte"
	import { copyValue } from "../shared/clipboard"
	import Dialog from "../shared/Dialog.svelte"
	import { formatClock } from "../shared/duration"
	import Icon from "../shared/Icon.svelte"
	import MoreActionsMenu from "../shared/MoreActionsMenu.svelte"
	import ProfileImage from "../shared/ProfileImage.svelte"
	import {
		getRobloxPageOpener,
		openInBrowserUnavailableReason,
		robloxCreatorStoreAssetUrl,
	} from "../shared/roblox-pages"

	// GameSongDialog shows a song of a game and plays it with the app's own
	// controls. Opening a song is the request to play it, so it starts as soon
	// as it loads, and stops when the dialog closes.
	let {
		song,
		gameName,
		accountId,
		onClose,
	}: {
		song: GameSong
		gameName: string
		// accountId is the account that downloads the song, because Roblox
		// serves audio only to a signed-in account.
		accountId: number
		onClose: () => void
	} = $props()

	const id = $props.id(),
		robloxPages = getRobloxPageOpener(),
		notifications = getNotificationCenter()
	let audio = $state<HTMLAudioElement>(),
		isLoaded = $state(false),
		isPaused = $state(true),
		isWaiting = $state(false),
		isMuted = $state(false),
		volume = $state(1),
		currentTimeSeconds = $state(0),
		durationSeconds = $state(0),
		playError = $state("")

	const canPlay = $derived(accountId > 0),
		songUrl = $derived(canPlay ? `/game-songs/${accountId}/${song.assetId}` : ""),
		pageUrl = $derived(robloxCreatorStoreAssetUrl(song.assetId)),
		// The file can be shorter or longer than Roblox lists, so the player
		// trusts the file once it loads.
		shownDurationSeconds = $derived(durationSeconds || song.durationSeconds),
		canSeek = $derived(isLoaded && durationSeconds > 0),
		areControlsDisabled = $derived(!canPlay || !isLoaded),
		playLabel = $derived(
			canPlay
				? isPaused
					? "Play song"
					: "Pause song"
				: "Select an account to play songs",
		),
		isSilent = $derived(isMuted || volume === 0),
		heardVolume = $derived(isSilent ? 0 : volume),
		speakerIcon = $derived(
			isSilent
				? speakerSlashIcon
				: volume < 0.5
					? speakerLowIcon
					: speakerHighIcon,
		),
		muteLabel = $derived(isSilent ? "Turn on sound" : "Turn off sound"),
		timeLabel = $derived(
			`${formatClock(currentTimeSeconds)} / ${formatClock(shownDurationSeconds)}`,
		),
		moreActions = $derived<MenuAction[]>([
			{
				label: "Open in browser",
				icon: globeHemisphereWestIcon,
				disabled: !robloxPages.canOpen,
				tooltip: robloxPages.canOpen
					? undefined
					: openInBrowserUnavailableReason,
				onSelect: () => robloxPages.open(pageUrl),
			},
			{
				label: "Name",
				icon: textTIcon,
				section: "Copy",
				accessibleLabel: "Copy song name",
				onSelect: () => void copyValue(notifications, song.title, "Song name"),
			},
			{
				label: "Asset ID",
				icon: hashIcon,
				section: "Copy",
				detail: String(song.assetId),
				accessibleLabel: "Copy asset ID",
				onSelect: () =>
					void copyValue(notifications, String(song.assetId), "Asset ID"),
			},
			{
				label: "Song link",
				icon: linkIcon,
				section: "Copy",
				accessibleLabel: "Copy song link",
				onSelect: () => void copyValue(notifications, pageUrl, "Song link"),
			},
		])

	function togglePlay(): void {
		if (!audio) return
		if (audio.paused) void startPlayback(audio)
		else audio.pause()
	}

	async function startPlayback(player: HTMLAudioElement): Promise<void> {
		playError = ""
		try {
			await player.play()
		} catch (error) {
			// A pause interrupts the start, which is no failure. The WebView can
			// also refuse to start on its own, and Play stays available.
			if (
				error instanceof DOMException &&
				(error.name === "AbortError" || error.name === "NotAllowedError")
			)
				return
			playError = "Could not play the song. Try again."
		}
	}

	// Turning on sound at zero volume would stay silent, so it also raises
	// the volume to half.
	function toggleSound(): void {
		if (isSilent) {
			isMuted = false
			if (volume === 0) volume = 0.5
		} else isMuted = true
	}

	notifyErrors("Song not played", () => playError)
</script>

<svelte:window
	onkeydown={(event) => {
		if (event.key === "Escape") {
			event.preventDefault()
			onClose()
		}
	}} />

<Dialog
	class="max-w-md text-left"
	aria-labelledby={`${id}-title`}
	onBackdropClick={onClose}>
	<div class="flex flex-col gap-4">
		<div class="flex items-start gap-4">
			<span
				class="grid size-28 shrink-0 place-items-center overflow-hidden rounded-lg border border-line-subtle bg-raised"
				aria-hidden="true">
				<ProfileImage url={song.imageUrl} fallbackIcon={musicNotesIcon} />
			</span>
			<div class="flex min-w-0 flex-1 flex-col gap-1">
				<div class="flex items-start gap-3">
					<h2
						id={`${id}-title`}
						class="min-w-0 flex-1 leading-7 tracking-tight wrap-anywhere">
						{song.title}
					</h2>
					<div class="flex shrink-0 items-center gap-1">
						<MoreActionsMenu
							label={`${song.title} actions`}
							actions={moreActions} />
						<button
							class="ml-1 button-close"
							type="button"
							aria-label="Close dialog"
							onclick={onClose}>
							<Icon svg={xIcon} size={14} aria-hidden="true" />
						</button>
					</div>
				</div>
				<div class="metadata-line">
					<span class="select-text">ID: {song.assetId}</span>
					<span class="text-fg-faint" aria-hidden="true">·</span>
					<span>Song</span>
				</div>
				<div class="metadata-line">
					<span class="truncate">{gameName}</span>
				</div>
			</div>
		</div>

		<div class="flex items-center gap-2">
			<button
				class="button-icon"
				type="button"
				aria-label={playLabel}
				aria-busy={isWaiting && !isPaused}
				data-tooltip={playLabel}
				disabled={areControlsDisabled}
				onclick={togglePlay}>
				{#if canPlay && (!isLoaded || (isWaiting && !isPaused))}
					<Icon
						svg={circleNotchIcon}
						class="spinner"
						size={16}
						aria-hidden="true" />
				{:else}
					{#key isPaused}
						<Icon
							svg={isPaused ? playIcon : pauseIcon}
							class="animate-pop"
							size={16}
							aria-hidden="true" />
					{/key}
				{/if}
			</button>
			<label class="flex min-w-0 flex-1 items-center gap-2">
				<span class="sr-only">Song time</span>
				<input
					class="range min-w-0 flex-1"
					type="range"
					min="0"
					max={durationSeconds || 1}
					step="0.1"
					value={currentTimeSeconds}
					disabled={!canSeek}
					style:--range-fill={`${canSeek ? (currentTimeSeconds / durationSeconds) * 100 : 0}%`}
					aria-valuetext={timeLabel}
					oninput={(event) => {
						if (audio) audio.currentTime = event.currentTarget.valueAsNumber
					}} />
				<span class="shrink-0 font-mono text-2xs text-fg-muted tabular-nums"
					>{timeLabel}</span>
			</label>
			<button
				class="button-icon"
				type="button"
				aria-label={muteLabel}
				aria-pressed={isSilent}
				data-tooltip={muteLabel}
				disabled={areControlsDisabled}
				onclick={toggleSound}>
				{#key speakerIcon}
					<Icon
						svg={speakerIcon}
						class="animate-pop"
						size={16}
						aria-hidden="true" />
				{/key}
			</button>
			<label class="flex w-20 shrink-0 items-center">
				<span class="sr-only">Volume</span>
				<input
					class="range"
					type="range"
					min="0"
					max="1"
					step="0.05"
					value={heardVolume}
					disabled={areControlsDisabled}
					style:--range-fill={`${heardVolume * 100}%`}
					aria-valuetext={`${Math.round(heardVolume * 100)}%`}
					oninput={(event) => {
						volume = event.currentTarget.valueAsNumber
						isMuted = volume === 0
					}} />
			</label>
		</div>

		<section class="flex flex-col gap-1" aria-labelledby={`${id}-details`}>
			<h3 id={`${id}-details`} class="section-heading">Details</h3>
			<dl class="facts">
				<div>
					<dt>
						<Icon
							svg={microphoneStageIcon}
							size={16}
							aria-hidden="true" />Artist
					</dt>
					<dd>
						{#if song.artist}{song.artist}{:else}<span class="text-fg-muted"
								>Unavailable</span
							>{/if}
					</dd>
				</div>
				<div>
					<dt><Icon svg={clockIcon} size={16} aria-hidden="true" />Length</dt>
					<dd>
						{#if song.durationSeconds > 0}{formatClock(
								song.durationSeconds,
							)}{:else}<span class="text-fg-muted">Unavailable</span>{/if}
					</dd>
				</div>
			</dl>
		</section>
	</div>
</Dialog>

{#if canPlay}
	<audio
		bind:this={audio}
		src={songUrl}
		preload="auto"
		bind:paused={isPaused}
		bind:muted={isMuted}
		bind:volume
		bind:currentTime={currentTimeSeconds}
		bind:duration={durationSeconds}
		onloadeddata={(event) => {
			isLoaded = true
			void startPlayback(event.currentTarget)
		}}
		onwaiting={() => (isWaiting = true)}
		onplaying={() => (isWaiting = false)}
		onerror={() => (playError = "Could not play the song. Try again.")}></audio>
{/if}
