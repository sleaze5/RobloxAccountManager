<script lang="ts">
	import { notifyErrors } from "../notifications/error-notifications.svelte"
	import xIcon from "@phosphor-icons/core/regular/x.svg?raw"
	import Icon from "../shared/Icon.svelte"
	import { accountBackend } from "../backend/bridge"
	import type { StorageCandidate } from "../backend/bridge"
	import { errorMessage } from "../shared/errors"
	import Dialog from "../shared/Dialog.svelte"

	let {
			target,
			targetLabel,
			onClose,
		}: { target: StorageCandidate; targetLabel: string; onClose: () => void } =
			$props(),
		busy = $state(false),
		error = $state("")

	async function move(): Promise<void> {
		busy = true
		error = ""
		try {
			await accountBackend.MoveAppData(target.mode)
		} catch (cause) {
			error = errorMessage(cause, "Could not move the data. Try again.")
			busy = false
		}
	}

	function handleKeydown(event: KeyboardEvent): void {
		if (event.key === "Escape" && !busy) onClose()
	}

	notifyErrors("Data not moved", () => error)
</script>

<svelte:window onkeydown={handleKeydown} />

<Dialog
	class="max-w-sm text-left"
	role="alertdialog"
	aria-labelledby="move-data-title"
	aria-describedby="move-data-description">
	<div class="dialog-heading">
		<div>
			<h2 id="move-data-title">Move to {targetLabel} storage?</h2>
			<p id="move-data-description">
				The app restarts and moves the vault, backups, and settings to this
				folder:
			</p>
		</div>
		<button
			type="button"
			aria-label="Close dialog"
			disabled={busy}
			onclick={onClose}>
			<Icon svg={xIcon} size={14} aria-hidden="true" />
		</button>
	</div>
	<div class="mt-2 font-mono text-2xs wrap-anywhere text-fg-faint">
		{target.directory}
	</div>
	<ul class="mt-3 flex list-disc flex-col gap-1 pl-5 text-xs text-warning">
		<li>The app checks every file before it deletes the old copy.</li>
		<li>Open browsers close. The browser downloads again if needed.</li>
	</ul>
	<div class="dialog-actions">
		<button class="button" type="button" disabled={busy} onclick={onClose}
			>Cancel</button
		><button
			class="button-primary"
			type="button"
			disabled={busy}
			onclick={() => void move()}
			>{busy ? "Restarting…" : "Move and restart"}</button>
	</div>
</Dialog>
