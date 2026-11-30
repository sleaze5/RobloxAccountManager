<script lang="ts">
	import { notifyErrors } from "../notifications/error-notifications.svelte"
	import { searchTerms } from "../shared/search"
	import { matchesSetting } from "./settings-search"
	import { copyText } from "../shared/clipboard"
	import arrowsLeftRightIcon from "@phosphor-icons/core/regular/arrows-left-right.svg?raw"
	import copyIcon from "@phosphor-icons/core/regular/copy.svg?raw"
	import Icon from "../shared/Icon.svelte"
	import { onMount } from "svelte"
	import type { AccountStore } from "../accounts/account-store.svelte"
	import { accountBackend, FileState, StorageMode } from "../backend/bridge"
	import type { AppLocation } from "../backend/bridge"
	import MoveDataDialog from "../dialogs/MoveDataDialog.svelte"
	import type { NotificationCenter } from "../notifications/notification-center.svelte"
	import SettingsStatus from "./SettingsStatus.svelte"

	let {
			store,
			notifications,
			query = "",
		}: {
			store: AccountStore
			notifications: NotificationCenter
			query?: string
		} = $props(),
		location = $state<AppLocation | null>(null),
		error = $state(""),
		errorTitle = $state(""),
		moving = $state(false),
		terms = $derived(searchTerms(query))

	const other = $derived(
			location?.candidates?.find(
				(candidate) => candidate.mode !== location?.mode,
			),
		),
		currentLabel = $derived(modeLabel(location?.mode)),
		otherLabel = $derived(modeLabel(other?.mode))

	function setError(title: string, message: string): void {
		errorTitle = title
		error = message
	}

	function modeLabel(mode: StorageMode | undefined): string {
		return mode === StorageMode.ModePortable ? "Portable" : "Standard"
	}

	onMount(() => {
		let disposed = false
		void (async () => {
			try {
				const next = await accountBackend.GetAppLocation()
				if (!disposed) location = next
			} catch {
				if (!disposed) {
					setError(
						"Storage location not loaded",
						"Could not load the storage location. Try again.",
					)
				}
			}
		})()
		return () => {
			disposed = true
		}
	})

	async function copyPath(): Promise<void> {
		if (!location) return
		if (
			!(await copyText(
				notifications,
				location.directory,
				"Data folder path copied to clipboard.",
			))
		) {
			setError("Not copied", "Could not copy the data folder path. Try again.")
		}
	}

	notifyErrors(
		() => errorTitle,
		() => error,
	)
</script>

{#if (location || error) && (matchesSetting(terms, "storageLocation") || (other && matchesSetting(terms, "moveStorage")))}
	<section class="settings-section" aria-labelledby="vault-storage-title">
		<h3 id="vault-storage-title">Storage</h3>
		{#if location}<div class="settings-rows">
				{#if matchesSetting(terms, "storageLocation")}
					<div class="settings-row">
						<div class="settings-row-copy">
							<strong>Storage location</strong>
							<span
								>{location.mode === StorageMode.ModePortable
									? "Next to the app."
									: "In your user folder."}</span>
							<span class="font-mono text-2xs wrap-anywhere text-fg-faint"
								>{location.directory}</span>
							<SettingsStatus value={currentLabel} />
						</div>
						<button
							class="button"
							type="button"
							onclick={() => void copyPath()}>
							<Icon svg={copyIcon} size={14} aria-hidden="true" />
							Copy path
						</button>
					</div>
				{/if}

				{#if other && matchesSetting(terms, "moveStorage")}
					<div class="settings-row">
						<div class="settings-row-copy">
							<strong>Move to {otherLabel} storage</strong>
							<span
								>Move the vault, backups, and settings {other.mode ===
								StorageMode.ModePortable
									? "next to the app"
									: "to your user folder"}. The app restarts.</span>
						</div>
						<button
							class="button"
							type="button"
							disabled={store.busy ||
								store.vault.fileState !== FileState.FileStateReady}
							onclick={() => (moving = true)}>
							<Icon
								svg={arrowsLeftRightIcon}
								size={14}
								aria-hidden="true" />
							Move data
						</button>
					</div>
				{/if}
			</div>{/if}
	</section>

	{#if moving && other}
		<MoveDataDialog
			target={other}
			targetLabel={otherLabel}
			onClose={() => (moving = false)} />
	{/if}
{/if}
