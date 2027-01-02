<script lang="ts">
	import usersThreeIcon from "@phosphor-icons/core/regular/users-three.svg?raw"
	import type { UserPrimaryGroup } from "../backend/bridge"
	import CreatorRow from "./CreatorRow.svelte"
	import Icon from "./Icon.svelte"

	let { group }: { group: UserPrimaryGroup } = $props()
</script>

<div>
	<dt>
		<Icon svg={usersThreeIcon} size={16} aria-hidden="true" />Primary group
	</dt>
	<dd>
		<div class="w-72 max-w-full">
			<CreatorRow
				kind="Group"
				creatorId={group.id}
				name={group.name}
				hasVerifiedBadge={group.verified}
				memberRoleName={group.role}
				memberCount={group.members} />
		</div>
	</dd>
</div>
