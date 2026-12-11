import { AccountProfileSection, accountBackend } from "../backend/bridge"
import type { AccountScope } from "./account-scope"

export class RobuxBalance {
	// The amount is undefined while it loads and null when it is unavailable.
	amount = $state<number | null | undefined>(undefined)
	readonly #scope: AccountScope
	#request: ReturnType<typeof accountBackend.GetAccountProfile> | null = null

	constructor(scope: AccountScope) {
		this.#scope = scope
	}

	async load(): Promise<void> {
		if (!this.#scope.isCurrent) return
		void this.#request?.cancel()
		const request = accountBackend.GetAccountProfile(
			this.#scope.accountId,
			AccountProfileSection.ProfileSectionRobux,
		)
		this.#request = request
		this.amount = undefined
		let amount: number | null = null
		try {
			const profile = await this.#scope.track(request)
			amount = profile.robux
		} catch {
			// The backend logs the failure. The confirmation shows no balance.
		}
		if (request !== this.#request) return
		this.#request = null
		if (this.#scope.isCurrent) this.amount = amount
	}
}
