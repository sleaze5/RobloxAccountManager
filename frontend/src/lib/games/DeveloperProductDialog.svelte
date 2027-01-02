<script lang="ts">
	import hashIcon from "@phosphor-icons/core/regular/hash.svg?raw"
	import textTIcon from "@phosphor-icons/core/regular/text-t.svg?raw"
	import type { MenuAction } from "../shared/AnchoredActionMenu.svelte"
	import { copyValue } from "../shared/clipboard"
	import { getNotificationCenter } from "../notifications/notification-center.svelte"
	import {
		getRobloxPageOpener,
		openInBrowserAction,
		robloxGameStoreUrl,
	} from "../shared/roblox-pages"
	import shoppingBagIcon from "@phosphor-icons/core/regular/shopping-bag.svg?raw"
	import storefrontIcon from "@phosphor-icons/core/regular/storefront.svg?raw"
	import xIcon from "@phosphor-icons/core/regular/x.svg?raw"
	import type { DeveloperProduct } from "../backend/bridge"
	import { salePriceLabel } from "../inventory/inventory-prices"
	import Dialog from "../shared/Dialog.svelte"
	import Icon from "../shared/Icon.svelte"
	import MoreActionsMenu from "../shared/MoreActionsMenu.svelte"
	import ProfileImage from "../shared/ProfileImage.svelte"

	let {
		developerProduct,
		placeId,
		gameName,
		onClose,
	}: {
		developerProduct: DeveloperProduct
		placeId: number
		gameName: string
		onClose: () => void
	} = $props()

	const id = $props.id(),
		robloxPages = getRobloxPageOpener(),
		notifications = getNotificationCenter()
	const name = $derived(developerProduct.name || "Unnamed developer product"),
		moreActions = $derived<MenuAction[]>([
			openInBrowserAction(robloxPages, robloxGameStoreUrl(placeId)),
			{
				label: "Name",
				icon: textTIcon,
				section: "Copy",

				accessibleLabel: "Copy developer product name",
				onSelect: () =>
					void copyValue(notifications, name, "Developer product name"),
			},
			{
				label: "Developer product ID",
				icon: hashIcon,
				section: "Copy",
				detail: String(developerProduct.developerProductId),
				accessibleLabel: "Copy developer product ID",
				onSelect: () =>
					void copyValue(
						notifications,
						String(developerProduct.developerProductId),
						"Developer product ID",
					),
			},
		])
</script>

<svelte:window
	onkeydown={(event) => {
		if (event.key === "Escape") {
			event.preventDefault()
			onClose()
		}
	}} />

<Dialog
	class="max-w-lg text-left"
	aria-labelledby={`${id}-title`}
	onBackdropClick={onClose}>
	<div class="flex flex-col gap-4">
		<div class="flex items-start gap-4">
			<span class="thumbnail size-24" aria-hidden="true">
				<ProfileImage
					url={developerProduct.iconUrl}
					fallbackIcon={shoppingBagIcon} />
			</span>
			<div class="flex min-w-0 flex-1 flex-col gap-1">
				<div class="flex items-start gap-3">
					<h2
						id={`${id}-title`}
						class="min-w-0 flex-1 leading-7 tracking-tight wrap-anywhere">
						{name}
					</h2>
					<div class="flex shrink-0 items-center gap-1">
						<MoreActionsMenu
							label={`${name} actions`}
							actions={moreActions} />
						<button
							class="ml-1 button-close"
							type="button"
							aria-label="Close dialog"
							onclick={onClose}>
							<Icon svg={xIcon} size={14} aria-hidden="true" />
						</button>
					</div>
				</div>
				<div class="metadata-line">
					<span class="select-text"
						>ID: {developerProduct.developerProductId}</span>
					<span class="text-fg-faint" aria-hidden="true">·</span>
					<span>Developer product</span>
				</div>
				<div class="metadata-line"><span>{gameName}</span></div>
				<p
					class={[
						"inline-flex items-center gap-1 text-xs font-medium tabular-nums",
						developerProduct.isForSale ? "text-fg" : "text-fg-muted",
					]}>
					<Icon svg={storefrontIcon} size={14} aria-hidden="true" />
					{salePriceLabel(developerProduct, false)}
				</p>
				<p class="text-xs text-fg-muted">Players buy it inside the game.</p>
			</div>
		</div>

		<section class="flex flex-col gap-1" aria-labelledby={`${id}-description`}>
			<h3 id={`${id}-description`} class="section-heading">Description</h3>
			{#if developerProduct.description}
				<p class="text-block" data-variant="prose">
					{developerProduct.description}
				</p>
			{:else}
				<p class="text-xs text-fg-muted">No description provided.</p>
			{/if}
		</section>
	</div>
</Dialog>
