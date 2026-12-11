<script lang="ts">
	import bellIcon from "@phosphor-icons/core/regular/bell.svg?raw"
	import chatsIcon from "@phosphor-icons/core/regular/chats.svg?raw"
	import gameControllerIcon from "@phosphor-icons/core/regular/game-controller.svg?raw"
	import signInIcon from "@phosphor-icons/core/regular/sign-in.svg?raw"
	import userIcon from "@phosphor-icons/core/regular/user.svg?raw"
	import usersThreeIcon from "@phosphor-icons/core/regular/users-three.svg?raw"
	import Icon from "../shared/Icon.svelte"
	import LinkButton from "../shared/LinkButton.svelte"
	import ProfileImage from "../shared/ProfileImage.svelte"
	import { getProfilePreviews } from "../shared/profile-preview"
	import { RobloxNotificationImageKind } from "../backend/bridge"
	import type {
		RobloxNotificationUser,
		RobloxNotificationView,
	} from "../backend/bridge"
	import GameCard from "../games/GameCard.svelte"
	import { relativeTime } from "../shared/timestamp"

	let {
		notification,
		isDismissing,
		isDismissAllRunning,
		onDismiss,
		onOpenChat,
		onFollowUser,
	}: {
		notification: RobloxNotificationView
		isDismissing: boolean
		isDismissAllRunning: boolean
		onDismiss: () => void
		onOpenChat: (userId: number) => void
		onFollowUser: (user: RobloxNotificationUser) => void
	} = $props()

	const fallbackIcons: Record<RobloxNotificationImageKind, string> = {
			[RobloxNotificationImageKind.$zero]: bellIcon,
			[RobloxNotificationImageKind.RobloxNotificationImageUser]: userIcon,
			[RobloxNotificationImageKind.RobloxNotificationImageGroup]: usersThreeIcon,
			[RobloxNotificationImageKind.RobloxNotificationImageGame]:
				gameControllerIcon,
			[RobloxNotificationImageKind.RobloxNotificationImageOther]: bellIcon,
		},
		action = $derived(notification.action),
		previews = getProfilePreviews(),
		user = $derived(notification.user),
		userName = $derived(
			user ? user.displayName || user.username || `User ${user.userId}` : "",
		),
		canDismiss = $derived(!!notification.dismissAction)
</script>

<li
	class="flex min-w-0 animate-enter gap-3 rounded-lg border border-line p-3"
	aria-labelledby={`roblox-notification-${notification.id}`}>
	<span
		class="relative grid size-9 shrink-0 place-items-center overflow-hidden rounded-md border border-line-strong bg-raised"
		aria-hidden="true">
		<ProfileImage
			url={notification.imageUrl}
			fallbackIcon={fallbackIcons[notification.imageKind]} />
	</span>
	<div class="flex min-w-0 flex-1 flex-col gap-2">
		<div class="flex min-w-0 items-start gap-2">
			<div
				id={`roblox-notification-${notification.id}`}
				class="flex min-w-0 flex-1 flex-col gap-0.5 text-sm wrap-anywhere text-fg">
				{#if user}
					<p class="flex min-w-0 flex-wrap items-baseline gap-x-1">
						<button
							class="rounded-sm font-semibold hover:underline hover:underline-offset-2 focus-visible:outline-offset-2"
							type="button"
							data-tooltip="Show profile"
							onclick={() =>
								previews.show({
									kind: "User",
									userId: user.userId,
									username: user.username,
									displayName: user.displayName,
								})}>{userName}</button>
						{#if user.nickname}<span class="text-fg-muted"
								>(<span class="sr-only"
									>Nickname:
								</span>{user.nickname})</span
							>{/if}
						{#if user.username}<span class="text-xs text-fg-muted"
								>@{user.username}</span
							>{/if}
					</p>
				{:else if notification.title}
					<strong class="font-semibold">{notification.title}</strong>
				{/if}
				{#if notification.body}<p>{notification.body}</p>{/if}
			</div>
			{#if notification.createdAtMs}
				<time
					class="shrink-0 text-xs text-fg-muted"
					datetime={new Date(notification.createdAtMs).toISOString()}
					>{relativeTime(notification.createdAtMs)}</time>
			{/if}
		</div>
		{#if action?.join && action.join.universeId > 0}
			<div class="w-72 max-w-full animate-enter">
				<GameCard
					universeId={action.join.universeId}
					placeId={action.join.placeId} />
			</div>
		{/if}
		{#if canDismiss || action}
			<div class="flex flex-wrap items-center gap-2">
				{#if canDismiss}
					<button
						class="button"
						type="button"
						aria-busy={isDismissing}
						disabled={isDismissing || isDismissAllRunning}
						onclick={onDismiss}>
						{isDismissing ? "Dismissing…" : "Dismiss"}
					</button>
				{/if}
				{#if action?.join && user}
					{@const inviter = user}
					<button
						class="button"
						type="button"
						data-tooltip={`Fill launch options to follow ${userName}`}
						onclick={() => onFollowUser(inviter)}>
						<Icon svg={signInIcon} size={14} aria-hidden="true" />
						{action.label || "Join"}
					</button>
				{:else if action?.chatUserId}
					{@const userId = action.chatUserId}
					<button
						class="button"
						type="button"
						onclick={() => onOpenChat(userId)}>
						<Icon svg={chatsIcon} size={14} aria-hidden="true" />
						{action.label || "Chat"}
					</button>
				{:else if action?.linkUrl}
					{@const url = action.linkUrl}
					<LinkButton label={action.label || "Link"} {url} />
				{/if}
			</div>
		{/if}
	</div>
</li>
