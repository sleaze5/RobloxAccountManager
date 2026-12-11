<script lang="ts">
	import { notifyErrors } from "../notifications/error-notifications.svelte"
	import copyIcon from "@phosphor-icons/core/regular/copy.svg?raw"
	import eyeIcon from "@phosphor-icons/core/regular/eye.svg?raw"
	import eyeSlashIcon from "@phosphor-icons/core/regular/eye-slash.svg?raw"
	import lockKeyIcon from "@phosphor-icons/core/regular/lock-key.svg?raw"
	import { getNotificationCenter } from "../notifications/notification-center.svelte"
	import { copyValue } from "../shared/clipboard"
	import Icon from "../shared/Icon.svelte"
	import type { AccountStore } from "../accounts/account-store.svelte"
	import { replayValidationNudge } from "../shared/transitions"
	import Dialog from "../shared/Dialog.svelte"
	import { repository } from "../../../package.json"

	const notifications = getNotificationCenter()

	let { store }: { store: AccountStore } = $props(),
		password = $state(""),
		visible = $state(false),
		confirmation = $state(""),
		manual = $state(false),
		card = $state<HTMLDivElement>()
	const bridgeReleaseURL = `${repository.url.replace(/^git\+/, "").replace(/\.git$/, "")}/releases/tag/v0.9.2`,
		migrating = $derived(store.vault.migrationAvailable && !manual)

	async function migrate(): Promise<void> {
		if (await store.migrateLegacyVault(password)) password = ""
		else replayValidationNudge(card)
	}

	async function setAside(): Promise<void> {
		if (await store.setAsideLegacyVault(confirmation)) confirmation = ""
	}

	notifyErrors(
		() => store.errorTitle,
		() => store.error,
	)
</script>

<Dialog
	class="relative max-w-md text-left"
	aria-labelledby="legacy-vault-title"
	bind:card
	strong>
	<div
		class="mx-auto mb-3 grid size-8 place-items-center rounded-md border border-line-strong bg-raised text-fg">
		<Icon svg={lockKeyIcon} size={16} aria-hidden="true" />
	</div>
	{#if migrating}
		<h2 id="legacy-vault-title" class="text-center">
			Move your vault to the new format
		</h2>
		<p class="text-center">
			Version 0.9.2 saved your data before the update. Enter your master password
			to move it into a new vault.
		</p>
		<form
			novalidate
			onsubmit={(event) => {
				event.preventDefault()
				void migrate()
			}}>
			<label class="dialog-field">
				<span>Master password</span>
				<input
					bind:value={password}
					type={visible ? "text" : "password"}
					autocomplete="current-password"
					disabled={store.busy}
					required />
			</label>
			<button
				class="mt-2 button-text *:animate-pop"
				type="button"
				onclick={() => (visible = !visible)}>
				{#if visible}<Icon svg={eyeSlashIcon} size={14} aria-hidden="true" /> Hide
					password{:else}<Icon svg={eyeIcon} size={14} aria-hidden="true" /> Show
					password{/if}
			</button>
			{#if store.vault.passwordHint}
				<div class="mt-3 notice-note">Hint: {store.vault.passwordHint}</div>
			{/if}
			<button
				class="mt-3 button-primary h-8 w-full"
				type="submit"
				disabled={!password || store.busy}>
				{store.busy ? "Moving data…" : "Move data"}
			</button>
		</form>
		<button
			class="mt-2 button-text"
			type="button"
			disabled={store.busy}
			onclick={() => (manual = true)}>Other options</button>
	{:else}
		<h2 id="legacy-vault-title" class="text-center">Vault from an older version</h2>
		<p class="text-center">
			This vault uses the format from versions before 0.10.0. This version cannot
			open it.
		</p>
		<ul class="mt-3 flex list-disc flex-col gap-1 pl-5 text-xs text-fg-muted">
			<li>
				Download version 0.9.2, replace this app with it, and update from
				Settings under About. Your data moves over automatically.
			</li>
			<li>
				Or, if you have an export file, set the old vault aside below and create
				a new vault. Then open Add account, select Import data, and select your
				file.
			</li>
		</ul>
		<button
			class="mt-3 button w-full"
			type="button"
			onclick={() =>
				void copyValue(notifications, bridgeReleaseURL, "Version 0.9.2 link")}>
			<Icon svg={copyIcon} size={14} aria-hidden="true" />
			Copy version 0.9.2 link
		</button>
		<div class="mt-3 notice-warning">
			Set the old vault aside only if you have an export file. The app moves it to
			the recovery folder in storage/vault and does not delete it.
		</div>
		<form
			novalidate
			onsubmit={(event) => {
				event.preventDefault()
				void setAside()
			}}>
			<label class="dialog-field">
				<span>Type CONFIRM to confirm</span>
				<input bind:value={confirmation} autocomplete="off" />
			</label>
			<button
				class="mt-3 button-warning w-full"
				type="submit"
				disabled={confirmation !== "CONFIRM" || store.busy}>
				{store.busy ? "Setting aside…" : "Set aside old vault"}
			</button>
		</form>
		{#if store.vault.migrationAvailable}
			<button
				class="mt-2 button-text"
				type="button"
				disabled={store.busy}
				onclick={() => (manual = false)}>Back to moving your data</button>
		{/if}
	{/if}
</Dialog>
