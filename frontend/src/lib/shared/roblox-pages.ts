import globeHemisphereWestIcon from "@phosphor-icons/core/regular/globe-hemisphere-west.svg?raw"
import { createContext } from "svelte"
import type { MenuAction } from "./AnchoredActionMenu.svelte"

// The pages of the signed-in account have the same address for every account.
export const robloxHomeUrl = "https://www.roblox.com/home",
	robloxAvatarEditorUrl = "https://www.roblox.com/my/avatar",
	robloxTransactionsUrl = "https://www.roblox.com/transactions",
	robloxAppealsUrl = "https://www.roblox.com/report-appeals",
	robloxMarketplaceUrl = "https://www.roblox.com/catalog"

// robloxAccountSettingsUrl opens a tab of the account settings.
export function robloxAccountSettingsUrl(tab: "info" | "security" | "privacy"): string {
	return `https://www.roblox.com/my/account#!/${tab}`
}

export function robloxUserProfileUrl(userId: number | string): string {
	return `https://www.roblox.com/users/${userId}/profile`
}

export function robloxUserInventoryUrl(userId: number | string): string {
	return `https://www.roblox.com/users/${userId}/inventory`
}

export function robloxGroupUrl(groupId: number): string {
	return `https://www.roblox.com/communities/${groupId}`
}

export function robloxGroupStoreUrl(groupId: number): string {
	return `${robloxGroupUrl(groupId)}#!/store`
}

// robloxGroupSettingsUrl is the page where members with the permission change
// the settings, the members, and the join requests of a group.
export function robloxGroupSettingsUrl(groupId: number): string {
	return `https://www.roblox.com/communities/configure?id=${groupId}`
}

export function robloxGameUrl(placeId: number): string {
	return `https://www.roblox.com/games/${placeId}`
}

export function robloxGameServersUrl(placeId: number): string {
	return `${robloxGameUrl(placeId)}#!/game-instances`
}

// robloxGameStoreUrl lists the passes and the developer products of a game.
export function robloxGameStoreUrl(placeId: number): string {
	return `${robloxGameUrl(placeId)}#!/store`
}

// robloxGameDashboardUrl is the Creator Dashboard of a game, where its creator
// manages it.
export function robloxGameDashboardUrl(universeId: number): string {
	return `https://create.roblox.com/dashboard/creations/experiences/${universeId}/overview`
}

// robloxOwnedPrivateServersUrl lists the private servers of the signed-in user.
export function robloxOwnedPrivateServersUrl(userId: number | string): string {
	return `${robloxUserInventoryUrl(userId)}#!/private-servers`
}

export function robloxPrivateServerSettingsUrl(privateServerId: number): string {
	return `https://www.roblox.com/private-server/configure?privateServerId=${privateServerId}`
}

export function robloxCatalogItemUrl(assetId: number): string {
	return `https://www.roblox.com/catalog/${assetId}`
}

export function robloxBundleUrl(bundleId: number): string {
	return `https://www.roblox.com/bundles/${bundleId}`
}

export function robloxBadgeUrl(badgeId: number): string {
	return `https://www.roblox.com/badges/${badgeId}`
}

// robloxCreatorStoreAssetUrl is the Creator Store page of an asset that the
// Marketplace does not sell, such as audio.
export function robloxCreatorStoreAssetUrl(assetId: number): string {
	return `https://create.roblox.com/store/asset/${assetId}`
}

export function robloxEventUrl(eventId: string): string {
	return `https://www.roblox.com/events/${eventId}`
}

export function robloxGamePassUrl(gamePassId: number): string {
	return `https://www.roblox.com/game-pass/${gamePassId}`
}

// isRobloxPageUrl tells whether the browser of an account can open the
// address, which the backend allows only for Roblox pages.
export function isRobloxPageUrl(address: string): boolean {
	try {
		const parsed = new URL(address),
			host = parsed.hostname.toLowerCase().replace(/\.$/, "")
		return (
			parsed.protocol === "https:" &&
			!parsed.username &&
			!parsed.password &&
			(parsed.port === "" || parsed.port === "443") &&
			(host === "roblox.com" || host.endsWith(".roblox.com"))
		)
	} catch {
		return false
	}
}

// RobloxPageOpener opens a Roblox page in the managed browser of the selected
// account, which is signed in, so that the page shows what the account sees.
// The browser needs a saved account, so canOpen is false without one.
interface RobloxPageOpener {
	readonly canOpen: boolean
	open: (pageUrl: string) => void
}

export const openInBrowserUnavailableReason = "Add an account to open Roblox pages"

// openInBrowserAction is the menu action that opens a Roblox page for what the
// app cannot do. onOpen runs first, such as to close the menu.
export function openInBrowserAction(
	robloxPages: RobloxPageOpener,
	pageUrl: string,
	onOpen?: () => void,
): MenuAction {
	return {
		label: "Open in browser",
		icon: globeHemisphereWestIcon,
		disabled: !robloxPages.canOpen,
		tooltip: robloxPages.canOpen ? undefined : openInBrowserUnavailableReason,
		onSelect: () => {
			onOpen?.()
			robloxPages.open(pageUrl)
		},
	}
}

export const [getRobloxPageOpener, setRobloxPageOpener] =
	createContext<RobloxPageOpener>()
