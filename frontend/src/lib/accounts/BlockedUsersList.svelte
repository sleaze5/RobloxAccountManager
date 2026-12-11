<script lang="ts">
	import { notifyErrors } from "../notifications/error-notifications.svelte"
	import circleNotchIcon from "@phosphor-icons/core/regular/circle-notch.svg?raw"
	import prohibitIcon from "@phosphor-icons/core/regular/prohibit.svg?raw"
	import Icon from "../shared/Icon.svelte"
	import SettingsRowsSkeleton from "../shared/SettingsRowsSkeleton.svelte"
	import type { BlockedUser } from "../backend/bridge"
	import ProfileImage from "../shared/ProfileImage.svelte"
	import { getProfilePreviews } from "../shared/profile-preview"
	import type { BlockedUsersState } from "./blocked-users-state.svelte"

	let { blocked }: { blocked: BlockedUsersState } = $props()

	const previews = getProfilePreviews()

	function name(user: BlockedUser): string {
		return user.displayName || user.username || `User ${user.userId}`
	}

	notifyErrors("Blocked users not loaded", () => blocked.error)
</script>

{#if !blocked.users}
	{#if blocked.loading}
		<div class="settings-section">
			<SettingsRowsSkeleton label="Loading blocked users…" />
		</div>
	{/if}
{:else if blocked.users.length === 0}
	<div class="settings-section">
		<div class="empty-state">
			<Icon svg={prohibitIcon} size={28} aria-hidden="true" />
			<h3>No blocked users</h3>
			<p>Users that this account blocks on Roblox appear here.</p>
		</div>
	</div>
{:else}
	<ul class="settings-section settings-rows" aria-label="Blocked users">
		{#each blocked.users as user (user.userId)}
			<li class="settings-row justify-start gap-3">
				<span
					class="relative grid size-7 shrink-0 place-items-center overflow-hidden rounded-md border border-line-strong bg-raised"
					aria-hidden="true">
					<ProfileImage url={user.imageUrl} />
				</span>
				<div class="settings-row-copy">
					<strong
						><button
							class="rounded-sm hover:underline hover:underline-offset-2 focus-visible:outline-offset-2"
							type="button"
							data-tooltip="Show profile"
							onclick={() =>
								previews.show({
									kind: "User",
									userId: user.userId,
									username: user.username,
									displayName: user.displayName,
								})}>{name(user)}</button
						></strong>
					<span>{user.username ? `@${user.username}` : user.userId}</span>
				</div>
				<button
					class="button"
					type="button"
					aria-label={`Unblock ${name(user)}`}
					disabled={blocked.loading || blocked.unblocking !== null}
					onclick={() => void blocked.unblock(user)}>
					{#if blocked.unblocking === user.userId}
						<Icon
							svg={circleNotchIcon}
							class="spinner"
							size={14}
							aria-hidden="true" />
					{/if}
					Unblock
				</button>
			</li>
		{/each}
	</ul>
{/if}
