<script lang="ts">
	import { notifyErrors } from "../notifications/error-notifications.svelte"
	import eyeIcon from "@phosphor-icons/core/regular/eye.svg?raw"
	import eyeSlashIcon from "@phosphor-icons/core/regular/eye-slash.svg?raw"
	import shieldCheckIcon from "@phosphor-icons/core/regular/shield-check.svg?raw"
	import xIcon from "@phosphor-icons/core/regular/x.svg?raw"
	import Icon from "../shared/Icon.svelte"
	import type { AccountStore } from "../accounts/account-store.svelte"
	import { replayValidationNudge } from "../shared/transitions"
	import Dialog from "../shared/Dialog.svelte"

	let { store, onClose }: { store: AccountStore; onClose: () => void } = $props(),
		password = $state(""),
		visible = $state(false),
		card = $state<HTMLDivElement>()

	async function checkPassword(): Promise<void> {
		if (await store.checkVaultPassword(password)) {
			onClose()
		} else {
			replayValidationNudge(card)
		}
	}

	notifyErrors(
		() => store.errorTitle,
		() => store.error,
	)
</script>

<Dialog
	class="relative max-w-sm text-center"
	aria-labelledby="check-password-title"
	bind:card>
	<button
		class="absolute top-3 right-3 button-close"
		type="button"
		aria-label="Close dialog"
		disabled={store.busy}
		onclick={onClose}>
		<Icon svg={xIcon} size={14} aria-hidden="true" />
	</button>
	<form
		novalidate
		onsubmit={(event) => {
			event.preventDefault()
			void checkPassword()
		}}>
		<div
			class="mx-auto mb-3 grid size-8 place-items-center rounded-md border border-line-strong bg-raised text-fg">
			<Icon svg={shieldCheckIcon} size={16} aria-hidden="true" />
		</div>
		<h2 id="check-password-title">Check master password</h2>
		<p>Confirm that you still know the master password.</p>

		<label class="dialog-field">
			<span>Master password</span>
			<input
				bind:value={password}
				type={visible ? "text" : "password"}
				autocomplete="current-password"
				required />
		</label>
		<button
			class="mt-2 button-text *:animate-pop"
			type="button"
			onclick={() => (visible = !visible)}>
			{#if visible}<Icon svg={eyeSlashIcon} size={14} aria-hidden="true" /> Hide password{:else}<Icon
					svg={eyeIcon}
					size={14}
					aria-hidden="true" /> Show password{/if}
		</button>
		{#if store.vault.passwordHint}
			<div class="mt-3 notice-note">Hint: {store.vault.passwordHint}</div>
		{/if}
		<div class="dialog-actions">
			<button class="button" type="button" disabled={store.busy} onclick={onClose}
				>Cancel</button>
			<button
				class="button-primary"
				type="submit"
				disabled={!password || store.busy}>Check password</button>
		</div>
	</form>
</Dialog>
