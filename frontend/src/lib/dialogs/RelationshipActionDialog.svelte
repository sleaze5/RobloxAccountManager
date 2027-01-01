<script lang="ts">
	import { notifyErrors } from "../notifications/error-notifications.svelte"
	import xIcon from "@phosphor-icons/core/regular/x.svg?raw"
	import Icon from "../shared/Icon.svelte"
	import Dialog from "../shared/Dialog.svelte"
	import ProfileSummary from "../shared/ProfileSummary.svelte"
	import type { SocialUser } from "../backend/bridge"
	import {
		relationshipActionsById,
		relationshipButtonClass,
	} from "../social/relationship"
	import type { RelationshipActionId } from "../social/relationship"
	import { personName } from "../social/social-store.svelte"
	import type { SocialStore } from "../social/social-store.svelte"
	import type { Account } from "../accounts/account-model"
	import AccountConfirmationActions from "../shared/AccountConfirmationActions.svelte"

	let {
		store,
		account,
		person,
		actionId,
		onClose,
	}: {
		store: SocialStore
		account: Account
		person: SocialUser
		actionId: RelationshipActionId
		onClose: () => void
	} = $props()

	const action = $derived(relationshipActionsById[actionId]),
		pending = $derived(store.isActionPending(person.userId, actionId))

	function close(): void {
		if (pending) return
		store.relationshipError = ""
		onClose()
	}

	async function confirm(): Promise<void> {
		if (await store.runRelationshipAction(person, actionId)) onClose()
	}

	notifyErrors("Relationship not changed", () => store.relationshipError)
</script>

<Dialog
	class="max-w-sm text-left"
	role="alertdialog"
	aria-labelledby="relationship-action-title"
	aria-describedby="relationship-action-description">
	<div class="dialog-heading mb-2">
		<div>
			<h2 id="relationship-action-title" class="wrap-anywhere">
				{action.question(personName(person))}
			</h2>
			<p id="relationship-action-description">{action.consequence}</p>
		</div>
		<button
			type="button"
			aria-label="Close dialog"
			disabled={pending}
			onclick={close}>
			<Icon svg={xIcon} size={14} aria-hidden="true" />
		</button>
	</div>
	<div class="mt-3 flex border-y border-line-subtle py-1.5">
		<ProfileSummary
			kind="User"
			imageUrl={person.imageUrl}
			title={personName(person)}
			subtitle={person.username ? `@${person.username}` : `ID ${person.userId}`}
			hasVerifiedBadge={person.hasVerifiedBadge}
			isCompact />
	</div>
	<AccountConfirmationActions {account}>
		<button class="button" type="button" disabled={pending} onclick={close}
			>{action.tone === "warning" ? "Keep request" : "Cancel"}</button>
		<button
			class={action.tone === "neutral"
				? "button-primary"
				: relationshipButtonClass(action.tone)}
			type="button"
			aria-busy={pending}
			disabled={pending}
			onclick={() => void confirm()}>
			<Icon svg={action.icon} size={14} aria-hidden="true" />
			{pending ? action.progress : action.label}
		</button>
	</AccountConfirmationActions>
</Dialog>
