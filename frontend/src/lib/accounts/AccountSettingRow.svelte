<script lang="ts">
	import { notifyErrors } from "../notifications/error-notifications.svelte"
	import type { AccountSettingView } from "../backend/bridge"
	import SettingRow from "../shared/SettingRow.svelte"
	import type { SettingRadioOption } from "../shared/SettingRow.svelte"
	import TimeField from "../shared/TimeField.svelte"
	import type { AccountSettingValue } from "./account-settings-state.svelte"

	let {
		id,
		label,
		description,
		type,
		view,
		disabled = false,
		isLoading = false,
		saving = false,
		radioOptions = [],
		error = "",
		onToggle,
		onRadioSelect,
		onSaveValue,
	}: {
		id: string
		label: string
		description: string
		type: "toggle" | "radio" | "duration" | "time-window"
		view?: AccountSettingView
		disabled?: boolean
		isLoading?: boolean
		saving?: boolean
		radioOptions?: SettingRadioOption[]
		error?: string
		onToggle?: (checked: boolean) => void
		onRadioSelect?: (value: string) => void
		// onSaveValue saves the value of a "duration" or "time-window" row.
		onSaveValue?: (value: AccountSettingValue) => void
	} = $props()

	// A "duration" row selects up to 24 h, which Roblox treats as no limit. A
	// "time-window" row selects a start and an end time. Both keep the selected
	// value as a draft until Save, and the draft resets when the saved value
	// changes.
	const noLimit = 24 * 60,
		savedMinutes = $derived(view?.minutesValue ?? noLimit),
		savedStart = $derived(view?.timeWindowValue?.startMinutes ?? 22 * 60),
		savedEnd = $derived(view?.timeWindowValue?.endMinutes ?? 7 * 60)
	let draftMinutes = $derived(savedMinutes),
		draftStart = $derived(savedStart),
		draftEnd = $derived(savedEnd)
	const changed = $derived(
			type === "duration"
				? draftMinutes !== savedMinutes
				: draftStart !== savedStart || draftEnd !== savedEnd,
		),
		draftReason = $derived.by(() => {
			if (!changed) return ""
			if (type === "duration" && draftMinutes < 1)
				return "Select a limit of at least 1 minute."
			if (type === "time-window" && draftStart === draftEnd)
				return "Select an end time that is different from the start time."
			return ""
		})

	function saveDraft(): void {
		if (!changed || draftReason) return
		onSaveValue?.(
			type === "duration"
				? { minutesValue: draftMinutes }
				: {
						timeWindowValue: {
							startMinutes: draftStart,
							endMinutes: draftEnd,
						},
					},
		)
	}

	const isChecked = $derived.by(() => {
		if (!view) return false
		if (view.boolValue !== null && view.boolValue !== undefined) {
			return view.boolValue === true
		}
		if (view.stringValue) {
			return [
				"Enabled",
				"Yes",
				"AllUsers",
				"AllConnections",
				"Friends",
				"Discoverable",
			].includes(view.stringValue)
		}
		return false
	})

	const currentRadioValue = $derived(
			view?.valueState === "known" &&
				radioOptions.some((option) => option.value === view.stringValue)
				? (view.stringValue ?? "")
				: "",
		),
		unavailable = $derived(
			view?.unavailableReason ||
				(!view ? "This setting is unavailable for this account." : ""),
		),
		notes = $derived(
			isLoading
				? []
				: [
						...new Set([
							unavailable,
							draftReason,
							...(type === "toggle" || type === "radio"
								? radioOptions
								: []
							).map((option) =>
								option.disabled ? (option.reason ?? "") : "",
							),
						]),
					].filter(Boolean),
		),
		controlDisabled = $derived(disabled || saving || !view?.editable)

	notifyErrors("Setting not saved", () => error)
</script>

{#snippet timeControl()}
	<div class="flex flex-wrap items-center gap-x-3 gap-y-2">
		{#if type === "duration"}
			<TimeField
				{label}
				seconds={draftMinutes * 60}
				kind="duration"
				disabled={controlDisabled}
				onChange={(seconds) => (draftMinutes = seconds / 60)} />
			{#if draftMinutes === noLimit}<span class="text-xs text-fg-muted"
					>No limit</span
				>{/if}
		{:else}
			<TimeField
				label="Start time"
				seconds={draftStart * 60}
				kind="clock"
				disabled={controlDisabled}
				onChange={(seconds) => (draftStart = seconds / 60)} />
			<span class="text-xs text-fg-muted">to</span>
			<TimeField
				label="End time"
				seconds={draftEnd * 60}
				kind="clock"
				disabled={controlDisabled}
				onChange={(seconds) => (draftEnd = seconds / 60)} />
		{/if}
		<button
			class="button"
			type="button"
			disabled={controlDisabled || !changed || draftReason !== ""}
			onclick={saveDraft}>Save</button>
	</div>
{/snippet}

<SettingRow
	{id}
	{label}
	{description}
	type={type === "duration" || type === "time-window" ? "control" : type}
	control={timeControl}
	{isChecked}
	radioValue={currentRadioValue}
	{radioOptions}
	{notes}
	currentValueLabel={view && view.valueState !== "known" ? view.valueLabel : ""}
	disabled={controlDisabled}
	{isLoading}
	{saving}
	{onToggle}
	{onRadioSelect} />
