import {
	robloxAccountSettingsUrl,
	robloxAppealsUrl,
	robloxAvatarEditorUrl,
	robloxHomeUrl,
	robloxOwnedPrivateServersUrl,
	robloxTransactionsUrl,
	robloxUserInventoryUrl,
} from "../shared/roblox-pages"

// AccountPage names a page that opens in place of an account's profile.
export type AccountPage =
	| "avatar"
	| "inventory"
	| "chats"
	| "notifications"
	| "settings"

// accountPageLabels names the pages of an account profile, in the order of
// their tabs.
export const accountPageLabels: Record<AccountPage, string> = {
	avatar: "Avatar",
	inventory: "Inventory",
	chats: "Chats",
	notifications: "Notifications",
	settings: "Settings",
}

export const accountPages = Object.keys(accountPageLabels) as AccountPage[]

// AccountSettingsPageId names a page of the account settings.
export type AccountSettingsPageId =
	| "details"
	| "standing"
	| "privacy"
	| "servers"
	| "sessions"
	| "robux"

const robloxUrlBySettingsPage: Record<
	Exclude<AccountSettingsPageId, "servers">,
	string
> = {
	details: robloxAccountSettingsUrl("info"),
	standing: robloxAppealsUrl,
	privacy: robloxAccountSettingsUrl("privacy"),
	sessions: robloxAccountSettingsUrl("security"),
	robux: robloxTransactionsUrl,
}

// robloxAccountPageUrl is the Roblox page that shows the same as a page of the
// signed-in account. Roblox shows chats and notifications over every page, so
// they open Home.
export function robloxAccountPageUrl(
	page: AccountPage | "profile",
	userId: string,
	settingsPage: AccountSettingsPageId,
): string {
	switch (page) {
		case "avatar":
			return robloxAvatarEditorUrl
		case "inventory":
			return robloxUserInventoryUrl(userId)
		case "settings":
			return settingsPage === "servers"
				? robloxOwnedPrivateServersUrl(userId)
				: robloxUrlBySettingsPage[settingsPage]
		default:
			return robloxHomeUrl
	}
}
