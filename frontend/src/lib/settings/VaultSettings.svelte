<script lang="ts">
	import { notifyErrors } from "../notifications/error-notifications.svelte"
	import { searchTerms } from "../shared/search"
	import { matchesSetting } from "./settings-search"
	import keyIcon from "@phosphor-icons/core/regular/key.svg?raw"
	import lockKeyIcon from "@phosphor-icons/core/regular/lock-key.svg?raw"
	import shieldCheckIcon from "@phosphor-icons/core/regular/shield-check.svg?raw"
	import Icon from "../shared/Icon.svelte"
	import type { AccountStore } from "../accounts/account-store.svelte"
	import ChangeMasterPasswordDialog from "../dialogs/ChangeMasterPasswordDialog.svelte"
	import CheckMasterPasswordDialog from "../dialogs/CheckMasterPasswordDialog.svelte"
	import Timestamp from "../shared/Timestamp.svelte"
	import Select from "../shared/Select.svelte"
	import SettingsStatus from "./SettingsStatus.svelte"
	import {
		automaticUnlockDescription,
		automaticUnlockSummary,
	} from "../shared/automatic-unlock"

	type ActiveDialog = "check" | "change" | null
	const reminderOptions = [
		{ value: 7, label: "Every 7 days" },
		{ value: 30, label: "Every 30 days" },
		{ value: 90, label: "Every 90 days" },
		{ value: 0, label: "Never" },
	]

	let {
			store,
			query = "",
			onLock,
		}: { store: AccountStore; query?: string; onLock: () => void } = $props(),
		activeDialog = $state<ActiveDialog>(null),
		terms = $derived(searchTerms(query))

	function openDialog(dialog: Exclude<ActiveDialog, null>): void {
		store.clearError()
		activeDialog = dialog
	}

	function handleKeydown(event: KeyboardEvent): void {
		if (event.key !== "Escape") {
			return
		}
		if (activeDialog !== null && !store.busy) {
			activeDialog = null
		}
	}

	notifyErrors(
		() => store.errorTitle,
		() => store.error,
	)
</script>

<svelte:window onkeydown={handleKeydown} />

<section class="settings-section" aria-labelledby="vault-security-title">
	<h3 id="vault-security-title">Security</h3>
	<div class="settings-rows">
		{#if matchesSetting(terms, "vaultStatus")}
			<div class="settings-row">
				<div class="settings-row-copy">
					<strong>Vault status</strong>
					<span>
						{#if store.vault.lastPasswordCheckedAt}
							Master password last checked <Timestamp
								value={Date.parse(store.vault.lastPasswordCheckedAt)} />
						{:else}
							The master password has not been checked yet.
						{/if}
					</span>
					<SettingsStatus value="Unlocked" tone="success" />
				</div>
				<div class="flex items-center gap-2">
					<button
						class="button"
						type="button"
						disabled={store.busy}
						onclick={() => openDialog("check")}>
						<Icon svg={shieldCheckIcon} size={16} aria-hidden="true" />
						Check password
					</button>
					<button
						class="button"
						type="button"
						disabled={store.busy || !store.vault.unlocked}
						onclick={onLock}>
						<Icon svg={lockKeyIcon} size={16} aria-hidden="true" />
						Lock
					</button>
				</div>
			</div>
		{/if}

		{#if matchesSetting(terms, "automaticUnlock")}
			<div class="settings-row">
				<div class="settings-row-copy">
					<strong id="automatic-unlock-title">Automatic unlock</strong>
					<span id="automatic-unlock-description"
						>{automaticUnlockSummary}</span>
				</div>
				<label class="switch" data-tooltip={automaticUnlockDescription}>
					<input
						type="checkbox"
						role="switch"
						aria-labelledby="automatic-unlock-title"
						aria-describedby="automatic-unlock-description"
						checked={store.vault.automaticUnlock}
						disabled={store.busy || !store.vault.unlocked}
						onchange={(event) => {
							const enabled = event.currentTarget.checked
							event.currentTarget.checked = store.vault.automaticUnlock
							void store.setAutomaticUnlock(enabled)
						}} />
					<span aria-hidden="true"></span>
				</label>
			</div>
		{/if}

		{#if matchesSetting(terms, "changeMasterPassword")}
			<div class="settings-row">
				<div class="settings-row-copy">
					<strong>Change master password</strong>
					<span
						>Rotate the vault encryption key and update automatic unlock.</span>
				</div>
				<button
					class="button"
					type="button"
					disabled={store.busy}
					onclick={() => openDialog("change")}>
					<Icon svg={keyIcon} size={16} aria-hidden="true" />
					Change password
				</button>
			</div>
		{/if}

		{#if matchesSetting(terms, "passwordCheckReminder")}
			<div class="settings-row">
				<div class="settings-row-copy">
					<strong>Password check reminder</strong>
					<span
						>Select how often automatic unlock asks you to confirm the
						master password.</span>
				</div>
				<Select
					label="Password check reminder interval"
					value={store.vault.passwordCheckIntervalDays}
					options={reminderOptions}
					disabled={store.busy}
					onChange={(days) =>
						void store.setPasswordCheckIntervalDays(days)} />
			</div>
		{/if}
	</div>
</section>

{#if activeDialog === "check"}
	<CheckMasterPasswordDialog {store} onClose={() => (activeDialog = null)} />
{/if}

{#if activeDialog === "change"}
	<ChangeMasterPasswordDialog {store} onClose={() => (activeDialog = null)} />
{/if}
