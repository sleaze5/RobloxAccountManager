<script lang="ts" module>
	import type { CreatorKind } from "./creator-images"

	export type ProfileCardKind = CreatorKind | "Game"
</script>

<script lang="ts">
	import bookmarkFillIcon from "@phosphor-icons/core/fill/bookmark-simple-fill.svg?raw"
	import starFillIcon from "@phosphor-icons/core/fill/star-fill.svg?raw"
	import caretRightIcon from "@phosphor-icons/core/regular/caret-right.svg?raw"
	import gameControllerIcon from "@phosphor-icons/core/regular/game-controller.svg?raw"
	import sealCheckIcon from "@phosphor-icons/core/regular/seal-check.svg?raw"
	import userIcon from "@phosphor-icons/core/regular/user.svg?raw"
	import usersThreeIcon from "@phosphor-icons/core/regular/users-three.svg?raw"
	import Icon from "./Icon.svelte"
	import type { LabeledBadge } from "./labeled-badge"
	import LabeledBadges from "./LabeledBadges.svelte"
	import ProfileImage from "./ProfileImage.svelte"

	// ProfileCard shows a Roblox user, group, or game: its image, its name, a
	// line below the name, and badges. With an action, the whole card is a
	// button that ends in a caret.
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
		action,
	}: {
		kind: ProfileCardKind
		imageUrl: string
		// cornerImageUrl shows a small image on the corner of the image, such
		// as the root place of a subplace.
		cornerImageUrl?: string
		title: string
		// context names what the card belongs to, such as the root place of a
		// subplace.
		context?: string
		// subtitle is the username of a user, a short fact about a group, or
		// the creator of a game.
		subtitle: string
		hasVerifiedBadge?: boolean
		// hasVerifiedCreator marks the creator that the subtitle of a game
		// names as verified.
		hasVerifiedCreator?: boolean
		// isFavorite marks a saved account with the Favorite tag.
		isFavorite?: boolean
		// isBookmarked marks a bookmarked game.
		isBookmarked?: boolean
		badges?: LabeledBadge[]
		action?: { label: string; open: () => void }
	} = $props()

	const fallbackIcons: Record<ProfileCardKind, string> = {
		User: userIcon,
		Group: usersThreeIcon,
		Game: gameControllerIcon,
	}

	const cardClass =
		"flex h-full w-full min-w-0 flex-col gap-2 rounded-lg border border-line p-2 text-left"
</script>

{#snippet content()}
	<span class="flex min-w-0 items-center gap-2">
		<span class="relative shrink-0" aria-hidden="true">
			<span
				class="grid size-8 place-items-center overflow-hidden rounded-md border border-line-strong bg-raised">
				<ProfileImage url={imageUrl} fallbackIcon={fallbackIcons[kind]} />
			</span>
			{#if cornerImageUrl}<span
					class="absolute -right-1 -bottom-1 grid size-4 place-items-center overflow-hidden rounded-sm border border-line-strong bg-raised ring-2 ring-canvas"
					><ProfileImage
						url={cornerImageUrl}
						fallbackIcon={fallbackIcons[kind]} /></span
				>{/if}
		</span>
		<span class="flex min-w-0 flex-1 flex-col leading-snug">
			<span class="flex min-w-0 items-center gap-1">
				<strong class="truncate text-xs font-semibold text-fg">{title}</strong>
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
						aria-label="Favorite" />{/if}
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
		{#if action}<Icon
				svg={caretRightIcon}
				class="shrink-0 text-fg-faint"
				data-nudge="right"
				size={14}
				aria-hidden="true" />{/if}
	</span>
	{#if badges.length > 0}
		<span class="flex min-w-0 flex-wrap items-center gap-1">
			<LabeledBadges {badges} />
		</span>
	{/if}
{/snippet}

{#if action}
	<button
		class={[
			cardClass,
			"transition-colors duration-100 hover:border-line-strong hover:bg-hover",
		]}
		type="button"
		data-tooltip={action.label}
		data-tooltip-strong={title}
		onclick={action.open}>
		{@render content()}
		<span class="sr-only">{action.label}</span>
	</button>
{:else}
	<div class={cardClass}>
		{@render content()}
	</div>
{/if}
