import type { AccountScope } from "../accounts/account-scope"
import { accountBackend } from "../backend/bridge"

// MemberHeadshots loads the profile pictures of the users in a group list, one
// loaded page at a time.
export class MemberHeadshots {
	#imageUrlByUserId = $state.raw(new Map<number, string>())
	readonly #scope: AccountScope

	constructor(scope: AccountScope) {
		this.#scope = scope
	}

	imageUrl(userId: number): string {
		return this.#imageUrlByUserId.get(userId) ?? ""
	}

	async load(userIds: number[]): Promise<void> {
		const missing = userIds.filter((userId) => !this.#imageUrlByUserId.has(userId))
		if (missing.length === 0) return
		try {
			const headshots = await this.#scope.track(
				accountBackend.GetAvatarHeadshots(missing),
			)
			const nextImageUrlByUserId = new Map(this.#imageUrlByUserId)
			for (const headshot of headshots ?? []) {
				nextImageUrlByUserId.set(headshot.robloxUserId, headshot.imageUrl)
			}
			this.#imageUrlByUserId = nextImageUrlByUserId
		} catch {
			// The rows show the default image, and the backend logs the failure.
		}
	}
}
