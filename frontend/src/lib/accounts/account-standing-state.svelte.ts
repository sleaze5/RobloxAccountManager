import { accountBackend } from "../backend/bridge"
import type { AccountStanding, AccountViolation } from "../backend/bridge"
import type { AccountStore } from "./account-store.svelte"
import { AccountScope } from "./account-scope"
import { errorMessage } from "../shared/errors"
import { isFresh } from "../shared/freshness"

const keptPageName = "account-standing"

interface KeptStanding {
	standing: AccountStanding
	violations: AccountViolation[]
	nextPageToken: string
}

export class AccountStandingState {
	standing = $state<AccountStanding | null>(null)
	violations = $state<AccountViolation[] | null>(null)
	nextPageToken = $state("")
	loading = $state(false)
	loadingMore = $state(false)
	error = $state("")
	#requestCount = 0
	#fetchedAt = 0
	readonly #scope: AccountScope

	constructor(accountId: number, store: AccountStore) {
		this.#scope = new AccountScope(accountId, store)
		const kept = this.#scope.readKept<KeptStanding>(keptPageName)
		if (kept) {
			this.standing = kept.value.standing
			this.violations = kept.value.violations
			this.nextPageToken = kept.value.nextPageToken
			this.#fetchedAt = kept.fetchedAt
		}
	}

	get isFresh(): boolean {
		return isFresh(this.#fetchedAt)
	}

	async refresh(): Promise<void> {
		if (!this.#scope.isCurrent || this.loading) return
		const requestCount = ++this.#requestCount,
			isCurrentRequest = () =>
				this.#scope.isCurrent && requestCount === this.#requestCount
		this.loading = true
		this.loadingMore = false
		this.error = ""
		try {
			const [standing, page] = await Promise.all([
				this.#scope.track(
					accountBackend.GetAccountStanding(this.#scope.accountId),
				),
				this.#scope.track(
					accountBackend.GetAccountViolations(this.#scope.accountId, ""),
				),
			])
			if (!isCurrentRequest()) return
			this.standing = standing
			this.violations = page.violations ?? []
			this.nextPageToken = page.nextPageToken
			this.#fetchedAt = Date.now()
		} catch (error) {
			if (!isCurrentRequest()) return
			this.error = errorMessage(
				error,
				"Could not load the account standing. Refresh to try again.",
			)
		} finally {
			if (isCurrentRequest()) this.loading = false
		}
	}

	async loadMore(): Promise<void> {
		if (
			!this.#scope.isCurrent ||
			this.loading ||
			this.loadingMore ||
			!this.nextPageToken
		) {
			return
		}
		const requestCount = ++this.#requestCount,
			isCurrentRequest = () =>
				this.#scope.isCurrent && requestCount === this.#requestCount
		this.loadingMore = true
		this.error = ""
		try {
			const page = await this.#scope.track(
				accountBackend.GetAccountViolations(
					this.#scope.accountId,
					this.nextPageToken,
				),
			)
			if (!isCurrentRequest()) return
			this.violations = [...(this.violations ?? []), ...(page.violations ?? [])]
			this.nextPageToken = page.nextPageToken
		} catch (error) {
			if (!isCurrentRequest()) return
			this.error = errorMessage(
				error,
				"Could not load more violations. Try again.",
			)
		} finally {
			if (isCurrentRequest()) this.loadingMore = false
		}
	}

	dispose(): void {
		if (this.standing && this.violations) {
			this.#scope.keep<KeptStanding>(keptPageName, {
				value: {
					standing: this.standing,
					violations: this.violations,
					nextPageToken: this.nextPageToken,
				},
				fetchedAt: this.#fetchedAt,
			})
		}
		this.#scope.dispose()
		this.#requestCount++
		this.standing = null
		this.violations = null
		this.loading = false
		this.loadingMore = false
		this.error = ""
	}
}
