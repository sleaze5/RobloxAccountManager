<script lang="ts">
	import caretDownIcon from "@phosphor-icons/core/regular/caret-down.svg?raw"
	import gavelIcon from "@phosphor-icons/core/regular/gavel.svg?raw"
	import fileTextIcon from "@phosphor-icons/core/regular/file-text.svg?raw"
	import chatTextIcon from "@phosphor-icons/core/regular/chat-text.svg?raw"
	import clockCounterClockwiseIcon from "@phosphor-icons/core/regular/clock-counter-clockwise.svg?raw"
	import hashIcon from "@phosphor-icons/core/regular/hash.svg?raw"
	import scalesIcon from "@phosphor-icons/core/regular/scales.svg?raw"
	import Icon from "../shared/Icon.svelte"
	import Timestamp from "../shared/Timestamp.svelte"
	import { relativeTime } from "../shared/timestamp"
	import type { AccountViolation } from "../backend/bridge"
	import {
		appealStateLabels,
		violationName,
		violationStateLabels,
	} from "./account-standing"

	let {
		violation,
		isExpanded,
		onToggle,
		onAppeal,
	}: {
		violation: AccountViolation
		isExpanded: boolean
		onToggle: () => void
		onAppeal: () => void
	} = $props()

	const detailsId = $props.id(),
		summary = $derived(
			[
				violationStateLabels[violation.state],
				violation.appealByMs
					? `Appeal closes ${relativeTime(violation.appealByMs)}`
					: "",
			]
				.filter(Boolean)
				.join(" · "),
		)
</script>

<li class="flex flex-col border-b border-line-subtle last:border-b-0">
	<div class="flex min-h-11 items-center gap-3 px-3 py-2.5">
		<button
			class="flex min-w-0 flex-1 items-center gap-3 rounded-sm text-left focus-visible:outline-offset-2"
			type="button"
			aria-expanded={isExpanded}
			aria-controls={detailsId}
			onclick={onToggle}>
			<Icon
				svg={caretDownIcon}
				class={[
					"shrink-0 text-fg-muted transition-transform duration-100 ease-out",
					isExpanded && "rotate-180",
				]}
				size={14}
				aria-hidden="true" />
			<span class="settings-row-copy">
				<strong>{violationName(violation)}</strong>
				<span class="truncate">{summary}</span>
			</span>
		</button>
		{#if violation.createdAtMs}<span class="shrink-0 text-2xs text-fg-muted"
				><Timestamp value={violation.createdAtMs} /></span
			>{/if}
	</div>
	{#if isExpanded}
		<div id={detailsId} class="flex animate-enter flex-col gap-3 px-3 pb-3 pl-9">
			<dl class="facts">
				<div>
					<dt><Icon svg={scalesIcon} size={16} aria-hidden="true" />Rules</dt>
					<dd>
						<span
							>{violation.rules?.length
								? violation.rules.join(", ")
								: "Not shared by Roblox"}</span>
					</dd>
				</div>
				{#if violation.note}
					<div>
						<dt>
							<Icon svg={fileTextIcon} size={16} aria-hidden="true" />Note
							from Roblox
						</dt>
						<dd>
							<span class="whitespace-pre-line">{violation.note}</span>
						</dd>
					</div>
				{/if}
				{#each violation.evidence ?? [] as evidence, index (`${evidence.label}-${index}`)}
					<div>
						<dt>
							<Icon
								svg={chatTextIcon}
								size={16}
								aria-hidden="true" />{evidence.label}
						</dt>
						<dd>
							{#if evidence.text}<span class="whitespace-pre-line"
									>{evidence.text}</span
								>{:else}<Timestamp value={evidence.atMs} />{/if}
						</dd>
					</div>
				{/each}
				{#each violation.appeals ?? [] as appeal, index (index)}
					<div data-tone={appeal.state === "denied" ? "warning" : undefined}>
						<dt>
							<Icon
								svg={clockCounterClockwiseIcon}
								size={16}
								aria-hidden="true" />Appeal {index + 1}
						</dt>
						<dd>
							<span>{appealStateLabels[appeal.state]}</span>
							{#if appeal.createdAtMs}<small
									>{relativeTime(appeal.createdAtMs)}</small
								>{/if}
						</dd>
					</div>
				{/each}
				<div>
					<dt>
						<Icon svg={hashIcon} size={16} aria-hidden="true" />Violation ID
					</dt>
					<dd><span class="font-mono">{violation.id}</span></dd>
				</div>
			</dl>
			{#if violation.appealByMs}
				<div class="flex flex-wrap items-center gap-3">
					{#if violation.canAppealInApp}
						<button class="button" type="button" onclick={onAppeal}>
							<Icon svg={gavelIcon} size={14} aria-hidden="true" />
							Send appeal
						</button>
					{/if}
					<p class="text-xs text-fg-muted">
						{violation.canAppealInApp
							? `${violation.appealAttemptsLeft} ${violation.appealAttemptsLeft === 1 ? "appeal" : "appeals"} left.`
							: "Roblox takes the appeal of this violation through Roblox Support."}
						Appeal closes {relativeTime(violation.appealByMs)}.
					</p>
				</div>
			{/if}
		</div>
	{/if}
</li>
