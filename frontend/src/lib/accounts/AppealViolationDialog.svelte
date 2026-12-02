<script lang="ts">
	import { notifyErrors } from "../notifications/error-notifications.svelte"
	import circleNotchIcon from "@phosphor-icons/core/regular/circle-notch.svg?raw"
	import xIcon from "@phosphor-icons/core/regular/x.svg?raw"
	import Icon from "../shared/Icon.svelte"
	import Dialog from "../shared/Dialog.svelte"
	import AccountConfirmationActions from "../shared/AccountConfirmationActions.svelte"
	import { accountBackend } from "../backend/bridge"
	import type { AccountViolation } from "../backend/bridge"
	import type { NotificationCenter } from "../notifications/notification-center.svelte"
	import { errorMessage } from "../shared/errors"
	import { replayValidationNudge } from "../shared/transitions"
	import type { Account } from "./account-model"
	import { violationName } from "./account-standing"

	let {
		account,
		violation,
		notifications,
		onSent,
		onClose,
	}: {
		account: Account
		violation: AccountViolation
		notifications: NotificationCenter
		onSent: () => void
		onClose: () => void
	} = $props()

	// The appeal form of the Roblox Safety dashboard takes 1000 characters.
	const maxMessageLength = 1000

	let message = $state(""),
		sending = $state(false),
		error = $state(""),
		card = $state<HTMLDivElement>()
	const messageLength = $derived(message.trim().length),
		isTooLong = $derived(messageLength > maxMessageLength)

	function close(): void {
		if (!sending) onClose()
	}

	async function send(): Promise<void> {
		if (sending) return
		if (isTooLong) {
			replayValidationNudge(card)
			return
		}
		sending = true
		error = ""
		try {
			await accountBackend.AppealAccountViolation(
				account.id,
				violation.id,
				message.trim(),
			)
			notifications.show({
				id: `violation-appeal-${account.id}-${violation.id}`,
				title: "Appeal sent",
				tone: "success",
				message: `Roblox reviews the appeal for @${account.username}.`,
			})
			onSent()
			onClose()
		} catch (cause) {
			error = errorMessage(cause, "Could not send the appeal. Try again.")
			sending = false
			replayValidationNudge(card)
		}
	}

	notifyErrors("Appeal not sent", () => error)
</script>

<svelte:window
	onkeydown={(event) => {
		if (event.key === "Escape") close()
	}} />

<Dialog class="max-w-md text-left" aria-labelledby="violation-appeal-title" bind:card>
	<form
		novalidate
		onsubmit={(event) => {
			event.preventDefault()
			void send()
		}}>
		<div class="dialog-heading mb-2">
			<div>
				<h2 id="violation-appeal-title">Send appeal</h2>
				<p>
					Roblox reviews the {violationName(violation).toLowerCase()} violation
					again. You have {violation.appealAttemptsLeft}
					{violation.appealAttemptsLeft === 1 ? "appeal" : "appeals"} left.
				</p>
			</div>
			<button
				type="button"
				aria-label="Close dialog"
				disabled={sending}
				onclick={close}>
				<Icon svg={xIcon} size={14} aria-hidden="true" />
			</button>
		</div>

		<label class="dialog-field">
			<span class="flex items-center justify-between gap-2"
				>Why are you appealing? (optional)<small class="font-mono tabular-nums"
					>{messageLength}/{maxMessageLength}</small
				></span>
			<textarea
				class="py-1.5 font-sans text-sm"
				placeholder="Tell Roblox why it should change its decision"
				aria-invalid={isTooLong || undefined}
				bind:value={message}
				disabled={sending}></textarea>
		</label>
		{#if isTooLong}
			<p class="mt-1 text-xs text-danger-muted" role="alert">
				Shorten the message to {maxMessageLength} characters.
			</p>
		{/if}

		<AccountConfirmationActions {account}>
			<button class="button" type="button" disabled={sending} onclick={close}
				>Cancel</button>
			<button class="button-primary" type="submit" disabled={sending}>
				{#if sending}
					<Icon
						svg={circleNotchIcon}
						class="spinner"
						size={14}
						aria-hidden="true" />
					Sending…
				{:else}
					Send appeal
				{/if}
			</button>
		</AccountConfirmationActions>
	</form>
</Dialog>
