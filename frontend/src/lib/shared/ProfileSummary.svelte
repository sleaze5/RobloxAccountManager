<script lang="ts" module>
	import type { CreatorKind } from "./creator-images"

	export type ProfileKind = CreatorKind | "Game"
</script>

<script lang="ts">
	import bookmarkFillIcon from "@phosphor-icons/core/fill/bookmark-simple-fill.svg?raw"
	import starFillIcon from "@phosphor-icons/core/fill/star-fill.svg?raw"
	import gameControllerIcon from "@phosphor-icons/core/regular/game-controller.svg?raw"
	import sealCheckIcon from "@phosphor-icons/core/regular/seal-check.svg?raw"
	import userIcon from "@phosphor-icons/core/regular/user.svg?raw"
	import usersThreeIcon from "@phosphor-icons/core/regular/users-three.svg?raw"
	import Icon from "./Icon.svelte"
	import type { LabeledBadge } from "./labeled-badge"
	import LabeledBadges from "./LabeledBadges.svelte"
	import ProfileImage from "./ProfileImage.svelte"

	// ProfileSummary is the content of every row that shows a Roblox user, a
	// group, or a game: its image, its name, a line below the name, and badges,
	// which move below the lines when the row is too narrow.
	let {
		kind,
		imageUrl,
		cornerImageUrl = "",
		title,
		context = "",
		subtitle,
		hasVerifiedBadge = false,
		hasVerifiedCreator = false,
		isFavorite = false,
		isBookmarked = false,
		badges = [],
		isCompact = false,
	}: {
		kind: ProfileKind
		imageUrl: string
		// cornerImageUrl shows a small image on the corner of the image, such
		// as the root place of a subplace.
		cornerImageUrl?: string
		title: string
		// context names what the row belongs to, such as the root place of a
		// subplace.
		context?: string
		// subtitle is the username of a user, a short fact about a group, or
		// the creator of a game.
		subtitle: string
		hasVerifiedBadge?: boolean
		// hasVerifiedCreator marks the creator that the subtitle of a game
		// names as verified.
		hasVerifiedCreator?: boolean
		// isFavorite marks a saved account with the Favorite tag, or the
		// primary group of an account.
		isFavorite?: boolean
		// isBookmarked marks a bookmarked game.
		isBookmarked?: boolean
		badges?: LabeledBadge[]
		// isCompact suits a list inside a dialog or another row.
		isCompact?: boolean
	} = $props()

	const fallbackIcons: Record<ProfileKind, string> = {
		User: userIcon,
		Group: usersThreeIcon,
		Game: gameControllerIcon,
	}
</script>

<span class="flex min-w-0 flex-1 items-center gap-2">
	<span class="relative shrink-0" aria-hidden="true">
		<span class={["thumbnail", isCompact ? "size-7" : "size-9"]}>
			<ProfileImage url={imageUrl} fallbackIcon={fallbackIcons[kind]} />
		</span>
		{#if cornerImageUrl}<span
				class="thumbnail absolute -right-1 -bottom-1 size-4 ring-2 ring-canvas"
				><ProfileImage
					url={cornerImageUrl}
					fallbackIcon={fallbackIcons[kind]} /></span
			>{/if}
	</span>
	<span class="flex min-w-0 flex-1 flex-wrap items-center gap-x-2 gap-y-1">
		<span class="flex min-w-28 flex-1 flex-col leading-snug">
			<span class="flex min-w-0 items-center gap-1">
				<strong
					class={[
						"truncate font-semibold text-fg",
						isCompact ? "text-xs" : "text-sm",
					]}>{title}</strong>
				{#if hasVerifiedBadge}<Icon
						svg={sealCheckIcon}
						class="shrink-0 text-fg-muted"
						size={12}
						aria-label={kind === "Group"
							? "Verified group"
							: "Verified user"} />{/if}
				{#if isFavorite}<Icon
						svg={starFillIcon}
						class="shrink-0 animate-pop text-accent-strong"
						size={12}
						aria-label={kind === "Group"
							? "Primary group"
							: "Favorite"} />{/if}
				{#if isBookmarked}<Icon
						svg={bookmarkFillIcon}
						class="shrink-0 animate-pop text-accent-strong"
						size={12}
						aria-label="Bookmarked" />{/if}
			</span>
			{#if context}<small class="truncate text-2xs text-fg-muted">{context}</small
				>{/if}
			<span class="flex min-w-0 items-center gap-1 text-2xs text-fg-muted">
				<small class="truncate">{subtitle}</small>
				{#if hasVerifiedCreator}<Icon
						svg={sealCheckIcon}
						class="shrink-0"
						size={12}
						aria-label="Verified creator" />{/if}
			</span>
		</span>
		{#if badges.length > 0}
			<span class="flex min-w-0 flex-wrap items-center gap-1">
				<LabeledBadges {badges} />
			</span>
		{/if}
	</span>
</span>
