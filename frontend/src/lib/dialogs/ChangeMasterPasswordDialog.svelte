<script lang="ts">
	import { notifyErrors } from "../notifications/error-notifications.svelte"
	import AutomaticUnlockCheckbox from "./AutomaticUnlockCheckbox.svelte"
	import checkIcon from "@phosphor-icons/core/regular/check.svg?raw"
	import eyeIcon from "@phosphor-icons/core/regular/eye.svg?raw"
	import eyeSlashIcon from "@phosphor-icons/core/regular/eye-slash.svg?raw"
	import xIcon from "@phosphor-icons/core/regular/x.svg?raw"
	import Icon from "../shared/Icon.svelte"
	import type { AccountStore } from "../accounts/account-store.svelte"
	import { replayValidationNudge } from "../shared/transitions"
	import Dialog from "../shared/Dialog.svelte"
	import { passwordRequirements, passwordValid } from "./password-rules"

	let { store, onClose }: { store: AccountStore; onClose: () => void } = $props(),
		currentPassword = $state(""),
		newPassword = $state(""),
		confirmation = $state(""),
		hint = $state(""),
		automaticUnlock = $state(true),
		visible = $state(false),
		card = $state<HTMLDivElement>()
	const requirements = $derived(passwordRequirements(newPassword))

	async function changePassword(): Promise<void> {
		const changed = await store.changeVaultPassword(
			currentPassword,
			newPassword,
			confirmation,
			hint,
			automaticUnlock,
		)
		if (changed) {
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

<Dialog class="max-w-lg" aria-labelledby="change-password-title" bind:card>
	<form
		novalidate
		onsubmit={(event) => {
			event.preventDefault()
			void changePassword()
		}}>
		<div class="dialog-heading">
			<div>
				<h2 id="change-password-title">Change master password</h2>
				<p>
					This changes the vault encryption key and deletes backups that hold
					old secrets.
				</p>
			</div>
			<button
				type="button"
				aria-label="Close dialog"
				disabled={store.busy}
				onclick={onClose}>
				<Icon svg={xIcon} size={14} aria-hidden="true" />
			</button>
		</div>

		{#if store.vault.validAutomaticUnlock}
			<div class="mt-3 notice-note">
				Automatic unlock confirmed your access, so you do not need the current
				password.
			</div>
		{:else}
			<label class="dialog-field">
				<span>Current master password</span>
				<input
					bind:value={currentPassword}
					type={visible ? "text" : "password"}
					autocomplete="current-password"
					required />
			</label>
		{/if}
		<div class="grid grid-cols-2 gap-3">
			<label class="dialog-field">
				<span>New master password</span>
				<input
					bind:value={newPassword}
					type={visible ? "text" : "password"}
					autocomplete="new-password"
					required />
			</label>
			<label class="dialog-field">
				<span>Confirm new master password</span>
				<input
					bind:value={confirmation}
					type={visible ? "text" : "password"}
					autocomplete="new-password"
					required />
			</label>
		</div>
		<button
			class="mt-2 button-text *:animate-pop"
			type="button"
			onclick={() => (visible = !visible)}>
			{#if visible}<Icon svg={eyeSlashIcon} size={14} aria-hidden="true" /> Hide passwords{:else}<Icon
					svg={eyeIcon}
					size={14}
					aria-hidden="true" /> Show passwords{/if}
		</button>
		<ul class="checklist" data-touched={newPassword !== "" || undefined}>
			{#each requirements as requirement}
				<li data-valid={requirement[0] || undefined}>
					{#if requirement[0]}<Icon
							svg={checkIcon}
							size={14}
							aria-hidden="true" />{:else}<Icon
							svg={xIcon}
							size={14}
							aria-hidden="true" />{/if}{requirement[1]}
				</li>
			{/each}
			<li
				data-valid={(newPassword !== "" && newPassword === confirmation) ||
					undefined}>
				{#if newPassword !== "" && newPassword === confirmation}<Icon
						svg={checkIcon}
						size={14}
						aria-hidden="true" />{:else}<Icon
						svg={xIcon}
						size={14}
						aria-hidden="true" />{/if}Passwords match
			</li>
		</ul>
		<label class="dialog-field"
			><span>Password hint (optional)</span><input
				bind:value={hint}
				maxlength="480"
				autocomplete="off" /></label>
		<div class="mt-3 notice-warning">
			The app saves the hint as plain text. Do not put secrets in it.
		</div>
		<AutomaticUnlockCheckbox bind:checked={automaticUnlock} />
		<div class="dialog-actions">
			<button class="button" type="button" disabled={store.busy} onclick={onClose}
				>Cancel</button>
			<button
				class="button-primary"
				type="submit"
				disabled={!passwordValid(newPassword) ||
					newPassword !== confirmation ||
					(!currentPassword && !store.vault.validAutomaticUnlock) ||
					store.busy}>Change password</button>
		</div>
	</form>
</Dialog>
