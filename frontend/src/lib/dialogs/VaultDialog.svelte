<script lang="ts">
	import { focusAfterRender } from "../shared/focus-after-render"
	import { notifyErrors } from "../notifications/error-notifications.svelte"
	import AutomaticUnlockCheckbox from "./AutomaticUnlockCheckbox.svelte"
	import { onMount } from "svelte"
	import checkIcon from "@phosphor-icons/core/regular/check.svg?raw"
	import eyeIcon from "@phosphor-icons/core/regular/eye.svg?raw"
	import eyeSlashIcon from "@phosphor-icons/core/regular/eye-slash.svg?raw"
	import lockKeyIcon from "@phosphor-icons/core/regular/lock-key.svg?raw"
	import xIcon from "@phosphor-icons/core/regular/x.svg?raw"
	import Icon from "../shared/Icon.svelte"
	import { FileState } from "../backend/bridge"
	import type { Backup } from "../backend/bridge"
	import type { AccountStore } from "../accounts/account-store.svelte"
	import Select from "../shared/Select.svelte"
	import { replayValidationNudge } from "../shared/transitions"
	import Dialog from "../shared/Dialog.svelte"
	import { passwordRequirements, passwordValid } from "./password-rules"

	let { store }: { store: AccountStore } = $props(),
		password = $state(""),
		confirmation = $state(""),
		hint = $state(""),
		automaticUnlock = $state(true),
		visible = $state(false),
		backups = $state<Backup[]>([]),
		selectedBackup = $state(""),
		resetConfirmation = $state(""),
		recovery = $state(false),
		card = $state<HTMLDivElement>()

	const creating = $derived(store.vault.fileState === FileState.FileStateEmpty),
		incomplete = $derived(store.vault.fileState === FileState.FileStateIncomplete),
		recoveryMode = $derived(incomplete || recovery),
		passwordNoun = $derived(creating || incomplete ? "passwords" : "password"),
		requirements = $derived(passwordRequirements(password)),
		canCreate = $derived(
			passwordValid(password) && password === confirmation && !store.busy,
		)

	onMount(async () => {
		if (incomplete) {
			backups = await store.listBackups()
			selectedBackup = backups[0]?.name ?? ""
		}
	})

	async function submit(): Promise<void> {
		if (creating) {
			if (
				!(await store.createVault(
					password,
					confirmation,
					hint,
					automaticUnlock,
				))
			) {
				replayValidationNudge(card)
			}
			return
		}
		if (incomplete && store.vault.unlocked && store.vault.automaticUnlockRecovery) {
			if (
				!(await store.changeVaultPassword(
					"",
					password,
					confirmation,
					hint,
					automaticUnlock,
				))
			) {
				replayValidationNudge(card)
			}
			return
		}
		if (!(await store.unlockVault(password, automaticUnlock))) {
			replayValidationNudge(card)
		}
		// The lock screen closes with its Unlock button, so the focus moves on
		// to the list of the open page.
		if (store.vault.unlocked)
			void focusAfterRender('[data-list-item][tabindex="0"]')
	}

	async function restore(): Promise<void> {
		if (await store.restoreBackup(selectedBackup, password)) {
			password = ""
		}
	}

	async function reset(): Promise<void> {
		if (await store.resetVault(resetConfirmation)) {
			resetConfirmation = ""
			backups = []
		}
	}

	async function showRecovery(): Promise<void> {
		recovery = true
		backups = await store.listBackups()
		selectedBackup = backups[0]?.name ?? ""
	}

	notifyErrors(
		() => store.errorTitle,
		() => store.error,
	)
</script>

<Dialog
	class={["relative text-center", creating ? "max-w-md" : "max-w-sm"]}
	aria-labelledby="vault-title"
	bind:card
	strong>
	<form
		novalidate
		onsubmit={(event) => {
			event.preventDefault()
			void submit()
		}}>
		<div
			class="mx-auto mb-3 grid size-8 place-items-center rounded-md border border-line-strong bg-raised text-fg">
			<Icon svg={lockKeyIcon} size={16} aria-hidden="true" />
		</div>
		<h2 id="vault-title">
			{creating
				? "Create vault"
				: recoveryMode
					? "Recover vault"
					: "Unlock vault"}
		</h2>
		<p>
			{creating
				? "Create a master password for the encrypted vault."
				: recoveryMode
					? "The active vault files are missing or damaged. Repair the portable key, restore a backup, or reset the vault."
					: "Enter the master password to unlock the vault."}
		</p>

		{#if store.vault.startupError}
			<div class="mt-3 notice-warning">{store.vault.startupError}</div>
		{/if}
		{#if (store.vault.startupError || store.error) && !creating && !recoveryMode}
			<button
				class="mt-2 button-text *:animate-pop"
				type="button"
				onclick={() => void showRecovery()}>Recovery options</button>
		{/if}

		{#if recoveryMode && !store.vault.unlocked}
			<div class="mt-3 notice-note">
				vault.key and autounlock.key are security files. Do not edit them. Use
				the built-in backup and restore to copy them.
			</div>
			{#if backups.length > 0}
				<div class="dialog-field">
					<span>Verified backup candidate</span>
					<Select
						className="w-full"
						label="Verified backup candidate"
						value={selectedBackup}
						options={backups.map((backup) => ({
							value: backup.name,
							label: new Date(backup.createdAtMs).toLocaleString(),
						}))}
						disabled={store.busy}
						onChange={(name) => (selectedBackup = name)} />
				</div>
				<label class="dialog-field">
					<span>Backup master password</span>
					<input
						bind:value={password}
						type="password"
						autocomplete="current-password" />
				</label>
				<button
					class="mt-3 button-primary h-8 w-full"
					type="button"
					disabled={!password || store.busy}
					onclick={() => void restore()}>
					Restore selected backup
				</button>
			{/if}
			<div class="mt-3 notice-warning">
				Reset deletes vault.db, vault.key, and autounlock.key. Without a valid
				backup, you cannot recover the saved accounts.
			</div>
			<label class="dialog-field">
				<span>Type RESET to confirm</span>
				<input bind:value={resetConfirmation} autocomplete="off" />
			</label>
			<button
				class="mt-3 button-danger w-full"
				type="button"
				disabled={resetConfirmation !== "RESET" || store.busy}
				onclick={() => void reset()}>
				Reset vault
			</button>
		{:else}
			<label class="dialog-field">
				<span
					>{creating || incomplete
						? "New master password"
						: "Master password"}</span>
				<input
					bind:value={password}
					type={visible ? "text" : "password"}
					autocomplete={creating || incomplete
						? "new-password"
						: "current-password"}
					required />
			</label>
			<button
				class="mt-2 button-text *:animate-pop"
				type="button"
				onclick={() => (visible = !visible)}>
				{#if visible}<Icon svg={eyeSlashIcon} size={16} aria-hidden="true" /> Hide
					{passwordNoun}{:else}<Icon
						svg={eyeIcon}
						size={16}
						aria-hidden="true" /> Show
					{passwordNoun}{/if}
			</button>
			{#if !creating && !incomplete && store.vault.passwordHint}
				<div class="mt-3 notice-note">Hint: {store.vault.passwordHint}</div>
			{/if}
			{#if creating || incomplete}
				<label class="dialog-field">
					<span>Confirm master password</span>
					<input
						bind:value={confirmation}
						type={visible ? "text" : "password"}
						autocomplete="new-password"
						required />
				</label>
				<ul
					class="checklist"
					data-touched={password !== "" || undefined}
					aria-label="Password requirements">
					{#each requirements as requirement}
						<li data-valid={requirement[0] || undefined}>
							{#if requirement[0]}<Icon
									svg={checkIcon}
									size={14}
									aria-hidden="true" />{:else}<Icon
									svg={xIcon}
									size={14}
									aria-hidden="true" />{/if}
							{requirement[1]}
						</li>
					{/each}
					<li
						data-valid={(password !== "" && password === confirmation) ||
							undefined}>
						{#if password !== "" && password === confirmation}<Icon
								svg={checkIcon}
								size={14}
								aria-hidden="true" />{:else}<Icon
								svg={xIcon}
								size={14}
								aria-hidden="true" />{/if}
						Passwords match
					</li>
				</ul>
				<label class="dialog-field">
					<span>Password hint (optional)</span>
					<input bind:value={hint} maxlength="480" autocomplete="off" />
				</label>
				<div class="mt-3 notice-warning">
					The app saves the hint as plain text. Do not put secrets in it.
				</div>
			{/if}
			<AutomaticUnlockCheckbox bind:checked={automaticUnlock} />
			<button
				class="mt-3 button-primary h-8 w-full"
				type="submit"
				disabled={creating || incomplete
					? !canCreate
					: !password || store.busy}>
				{creating
					? store.busy
						? "Creating vault…"
						: "Create vault"
					: incomplete
						? store.busy
							? "Repairing portable key…"
							: "Repair portable key"
						: store.busy
							? "Unlocking…"
							: "Unlock"}
			</button>
		{/if}
	</form>
</Dialog>
