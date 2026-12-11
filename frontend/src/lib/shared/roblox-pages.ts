import { createContext } from "svelte"

export function robloxUserProfileUrl(userId: number | string): string {
	return `https://www.roblox.com/users/${userId}/profile`
}

export function robloxGroupUrl(groupId: number): string {
	return `https://www.roblox.com/communities/${groupId}`
}

export function robloxGameUrl(placeId: number): string {
	return `https://www.roblox.com/games/${placeId}`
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

export const [getRobloxPageOpener, setRobloxPageOpener] =
	createContext<RobloxPageOpener>()
