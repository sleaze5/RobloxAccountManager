<script lang="ts">
	import caretLeftIcon from "@phosphor-icons/core/regular/caret-left.svg?raw"
	import caretRightIcon from "@phosphor-icons/core/regular/caret-right.svg?raw"
	import circleNotchIcon from "@phosphor-icons/core/regular/circle-notch.svg?raw"
	import imageIcon from "@phosphor-icons/core/regular/image.svg?raw"
	import pauseIcon from "@phosphor-icons/core/regular/pause.svg?raw"
	import playIcon from "@phosphor-icons/core/regular/play.svg?raw"
	import speakerHighIcon from "@phosphor-icons/core/regular/speaker-high.svg?raw"
	import speakerLowIcon from "@phosphor-icons/core/regular/speaker-low.svg?raw"
	import speakerSlashIcon from "@phosphor-icons/core/regular/speaker-slash.svg?raw"
	import downloadSimpleIcon from "@phosphor-icons/core/regular/download-simple.svg?raw"
	import youtubeLogoIcon from "@phosphor-icons/core/regular/youtube-logo.svg?raw"
	import { accountBackend, GameMediaKind } from "../backend/bridge"
	import { notifyErrors } from "../notifications/error-notifications.svelte"
	import { getNotificationCenter } from "../notifications/notification-center.svelte"
	import { errorMessage } from "../shared/errors"
	import type { GameMedia } from "../backend/bridge"
	import { formatClock } from "../shared/duration"
	import ExpandedImageDialog from "../shared/ExpandedImageDialog.svelte"
	import Icon from "../shared/Icon.svelte"
	import LinkButton from "../shared/LinkButton.svelte"

	// GameMediaDialog shows the media of a game one at a time, as large as the
	// window allows. A Roblox video plays with the app's own controls below the
	// frame. A YouTube video shows its preview and offers its link to copy.
	let {
		gameName,
		accountId,
		media,
		initialIndex,
		onClose,
	}: {
		gameName: string
		// accountId is the account that downloads the original of an image,
		// which Roblox gives only to a signed-in account.
		accountId: number
		media: GameMedia[]
		initialIndex: number
		onClose: () => void
	} = $props()

	let index = $state(0),
		video = $state<HTMLVideoElement>(),
		hasVideoFailed = $state(false),
		isDownloading = $state(false),
		downloadError = $state(""),
		isVideoLoaded = $state(false),
		videoLoadCount = $state(0),
		isPaused = $state(true),
		isMuted = $state(false),
		volume = $state(1),
		isWaitingForVideo = $state(false),
		currentTimeSeconds = $state(0),
		durationSeconds = $state(0)

	$effect.pre(() => {
		index = Math.min(Math.max(initialIndex, 0), media.length - 1)
	})

	const current = $derived(media[index]),
		isVideo = $derived(current?.kind === GameMediaKind.MediaKindVideo),
		isYouTubeVideo = $derived(
			current?.kind === GameMediaKind.MediaKindYouTubeVideo,
		),
		noun = $derived(isVideo || isYouTubeVideo ? "Video" : "Image"),
		// The app serves each video from its own address, so that the player
		// can seek in it. Roblox keeps the file gzipped and cannot serve parts
		// of it.
		videoUrl = $derived(isVideo ? `/game-videos/${current.videoAssetId}` : ""),
		areVideoControlsDisabled = $derived(!isVideoLoaded || hasVideoFailed),
		canSeek = $derived(isVideoLoaded && durationSeconds > 0),
		playLabel = $derived(isPaused ? "Play video" : "Pause video"),
		// Sound is off when the video is muted or its volume is at zero, and the
		// speaker shows the level the user hears.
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
		downloadLabel = $derived(isVideo ? "Download video" : "Download image"),
		downloadUnavailableReason = $derived(
			!isVideo && accountId <= 0 ? "Select an account to download images" : "",
		),
		timeLabel = $derived(
			`${formatClock(currentTimeSeconds)} / ${formatClock(durationSeconds)}`,
		)

	// Opening a video is the request to play it, so it starts as soon as it
	// loads. Another video, or Try again, starts over.
	$effect(() => {
		void index
		void videoLoadCount
		hasVideoFailed = isVideoLoaded = false
		currentTimeSeconds = durationSeconds = 0
		isPaused = true
	})

	function step(direction: -1 | 1): void {
		index = (index + direction + media.length) % media.length
	}

	function togglePlay(): void {
		if (video?.paused) startPlayback()
		else video?.pause()
	}

	// Turning on sound at zero volume would stay silent, so it also raises
	// the volume to half.
	function toggleSound(): void {
		if (isSilent) {
			isMuted = false
			if (volume === 0) volume = 0.5
		} else isMuted = true
	}

	const notifications = getNotificationCenter()

	async function downloadShownMedia(): Promise<void> {
		if (isDownloading || downloadUnavailableReason) return
		const entry = current,
			isEntryVideo = isVideo,
			fileName = `${gameName} ${isEntryVideo ? "video" : "image"} ${index + 1}`
		isDownloading = true
		downloadError = ""
		try {
			const savedPath = isEntryVideo
				? await accountBackend.DownloadGameVideo(entry.videoAssetId, fileName)
				: await accountBackend.DownloadGameImage(
						accountId,
						entry.imageAssetId,
						fileName,
					)
			if (!savedPath) return
			notifications.show({
				id: "game-media-download",
				tone: "success",
				title: isEntryVideo ? "Video downloaded" : "Image downloaded",
				message: savedPath,
			})
		} catch (error) {
			downloadError = errorMessage(
				error,
				"Could not download the media. Try again.",
			)
		} finally {
			isDownloading = false
		}
	}

	notifyErrors("Media not downloaded", () => downloadError)

	function startPlayback(): void {
		video?.play().catch(() => {
			// The WebView can refuse to start a video on its own, and the
			// Play button stays available.
		})
	}
</script>

<!-- The arrow keys step through the media, except in the seek bar, which
uses them to seek. -->
<svelte:window
	onkeydown={(event) => {
		if (media.length < 2 || event.target instanceof HTMLInputElement) return
		if (event.key === "ArrowLeft") step(-1)
		else if (event.key === "ArrowRight") step(1)
	}} />

<ExpandedImageDialog label={`${gameName} media`} aspectRatio={16 / 9} {onClose}>
	{#snippet frame()}
		{#key index}
			{#if isVideo}
				{#if hasVideoFailed}
					<div class="empty-state">
						<p>Video unavailable</p>
						<button
							class="button"
							type="button"
							onclick={() => videoLoadCount++}>
							Try again
						</button>
					</div>
				{:else}
					{#key videoLoadCount}
						<!-- svelte-ignore a11y_media_has_caption: Roblox serves game videos without captions. -->
						<video
							bind:this={video}
							class="size-full animate-enter bg-deep object-contain"
							src={videoUrl}
							poster={current.imageUrl || undefined}
							preload="auto"
							aria-label={`${gameName} video`}
							bind:paused={isPaused}
							bind:muted={isMuted}
							bind:volume
							bind:currentTime={currentTimeSeconds}
							bind:duration={durationSeconds}
							onloadeddata={() => {
								isVideoLoaded = true
								startPlayback()
							}}
							onwaiting={() => (isWaitingForVideo = true)}
							onplaying={() => (isWaitingForVideo = false)}
							onerror={() => (hasVideoFailed = true)}
							onclick={togglePlay}></video>
					{/key}
					{#if !isVideoLoaded}
						{#if current.imageUrl}
							<img
								class="absolute inset-0 size-full bg-deep object-contain opacity-45"
								src={current.imageUrl}
								alt=""
								draggable="false"
								referrerpolicy="no-referrer" />
						{/if}
						<span class="absolute inset-0 m-auto size-fit" role="status">
							<Icon
								svg={circleNotchIcon}
								class="spinner text-fg-bright"
								size={28}
								aria-label="Loading video…" />
						</span>
					{/if}
				{/if}
			{:else if current.imageUrl}
				<img
					class="size-full animate-enter object-contain"
					src={current.imageUrl}
					alt={current.altText}
					draggable="false"
					referrerpolicy="no-referrer" />
				{#if isYouTubeVideo}
					<span
						class="absolute bottom-2 left-2 inline-flex h-6 max-w-4/5 items-center gap-1 rounded-sm bg-scrim px-2 text-xs font-medium text-fg-bright">
						<Icon svg={youtubeLogoIcon} size={14} aria-hidden="true" />
						<span class="truncate"
							>{current.videoTitle || "YouTube video"}</span>
					</span>
				{/if}
			{:else}
				<div class="empty-state">
					<Icon svg={imageIcon} size={28} aria-hidden="true" />
					<p>Image unavailable</p>
				</div>
			{/if}
		{/key}
	{/snippet}
	{#snippet controls()}
		<button
			class="button-ghost"
			type="button"
			aria-label="Previous"
			data-tooltip="Previous"
			disabled={media.length < 2}
			onclick={() => step(-1)}>
			<Icon svg={caretLeftIcon} data-nudge="left" size={16} aria-hidden="true" />
		</button>
		<span
			class="shrink-0 font-mono text-2xs text-fg-muted tabular-nums"
			aria-live="polite">{noun} {index + 1} of {media.length}</span>
		<button
			class="button-ghost"
			type="button"
			aria-label="Next"
			data-tooltip="Next"
			disabled={media.length < 2}
			onclick={() => step(1)}>
			<Icon
				svg={caretRightIcon}
				data-nudge="right"
				size={16}
				aria-hidden="true" />
		</button>
		{#if isVideo}
			<span class="mx-1 h-4 w-px shrink-0 bg-line-strong" aria-hidden="true"
			></span>
			<button
				class="button-ghost"
				type="button"
				aria-label={playLabel}
				aria-busy={isWaitingForVideo && !isPaused}
				data-tooltip={playLabel}
				disabled={areVideoControlsDisabled}
				onclick={togglePlay}>
				{#if isWaitingForVideo && !isPaused}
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
				<span class="sr-only">Video time</span>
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
						if (video) video.currentTime = event.currentTarget.valueAsNumber
					}} />
				<span class="shrink-0 font-mono text-2xs text-fg-muted tabular-nums"
					>{timeLabel}</span>
			</label>
			<button
				class="button-ghost"
				type="button"
				aria-label={muteLabel}
				aria-pressed={isSilent}
				data-tooltip={muteLabel}
				disabled={areVideoControlsDisabled}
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
					disabled={areVideoControlsDisabled}
					style:--range-fill={`${heardVolume * 100}%`}
					aria-valuetext={`${Math.round(heardVolume * 100)}%`}
					oninput={(event) => {
						volume = event.currentTarget.valueAsNumber
						isMuted = volume === 0
					}} />
			</label>
		{/if}
		{#if isVideo}<span
				class="mx-1 h-4 w-px shrink-0 bg-line-strong"
				aria-hidden="true"></span
			>{/if}
		{#if isYouTubeVideo}
			<span class="ml-auto"
				><LinkButton label="YouTube" url={current.videoPageUrl} /></span>
		{:else}
			<button
				class={[
					"button-ghost aria-disabled:cursor-not-allowed aria-disabled:opacity-45",
					!isVideo && "ml-auto",
				]}
				type="button"
				aria-label={downloadUnavailableReason
					? `${downloadLabel}: ${downloadUnavailableReason}`
					: isDownloading
						? "Downloading…"
						: downloadLabel}
				aria-busy={isDownloading}
				aria-disabled={downloadUnavailableReason ? true : undefined}
				data-tooltip={downloadUnavailableReason || downloadLabel}
				disabled={isDownloading}
				onclick={() => void downloadShownMedia()}>
				<Icon
					svg={isDownloading ? circleNotchIcon : downloadSimpleIcon}
					class={isDownloading ? "spinner" : undefined}
					size={16}
					aria-hidden="true" />
			</button>
		{/if}
	{/snippet}
</ExpandedImageDialog>
