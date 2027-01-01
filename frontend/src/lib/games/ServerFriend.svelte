<script lang="ts">
	import type { FriendInServer } from "../backend/bridge"
	import { getProfilePreviews } from "../shared/profile-preview"
	import ProfileRow from "../shared/ProfileRow.svelte"

	// ServerFriend is a friend of the shown account who plays a game, as a
	// compact row that opens their preview.
	let { friend }: { friend: FriendInServer } = $props()

	const previews = getProfilePreviews()
</script>

<li class="max-w-56 min-w-0">
	<ProfileRow
		kind="User"
		imageUrl={friend.imageUrl}
		title={friend.displayName}
		subtitle={`@${friend.username}`}
		isCompact
		action={{
			label: "Show profile",
			open: () =>
				previews.show({
					kind: "User",
					userId: friend.userId,
					username: friend.username,
					displayName: friend.displayName,
				}),
		}} />
</li>
