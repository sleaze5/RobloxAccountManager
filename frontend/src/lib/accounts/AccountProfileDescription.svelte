<script lang="ts">
	import clockCounterClockwiseIcon from "@phosphor-icons/core/regular/clock-counter-clockwise.svg?raw"
	import linkIcon from "@phosphor-icons/core/regular/link.svg?raw"
	import pencilSimpleIcon from "@phosphor-icons/core/regular/pencil-simple.svg?raw"
	import Icon from "../shared/Icon.svelte"
	import LinkButton from "../shared/LinkButton.svelte"
	import type { AccountProfileSnapshot } from "../backend/bridge"

	let {
		snapshot,
		isDescriptionUnavailable,
		disabled,
		onEditDescription,
	}: {
		snapshot: AccountProfileSnapshot
		isDescriptionUnavailable: boolean
		disabled: boolean
		onEditDescription: (description: string) => void
	} = $props()
</script>

<section
	class="flex flex-col gap-1 @4xl:col-span-2"
	aria-labelledby="profile-description-heading">
	<div class="flex items-center gap-1">
		<h3 id="profile-description-heading" class="section-heading">Description</h3>
		<button
			class="button-ghost-sm"
			type="button"
			aria-label="Edit description"
			data-tooltip="Edit description"
			disabled={disabled || isDescriptionUnavailable}
			onclick={() => onEditDescription(snapshot.description)}>
			<Icon svg={pencilSimpleIcon} size={14} aria-hidden="true" />
		</button>
	</div>
	{#if isDescriptionUnavailable}
		<p class="text-xs text-fg-muted">Unavailable</p>
	{:else}
		<p class="text-block" data-variant="prose">
			{snapshot.description || "No description yet."}
		</p>
	{/if}
	{#if snapshot.socialLinks?.length || snapshot.previousNames?.length}
		<dl class="facts">
			{#if snapshot.socialLinks?.length}
				<div>
					<dt>
						<Icon svg={linkIcon} size={16} aria-hidden="true" />Social links
					</dt>
					<dd>
						{#each snapshot.socialLinks as link (link.name)}
							<LinkButton label={link.name} url={link.url} />
						{/each}
					</dd>
				</div>
			{/if}
			{#if snapshot.previousNames?.length}
				<div>
					<dt>
						<Icon
							svg={clockCounterClockwiseIcon}
							size={16}
							aria-hidden="true" />Previous names
					</dt>
					<dd><span>{snapshot.previousNames.join(", ")}</span></dd>
				</div>
			{/if}
		</dl>
	{/if}
</section>
