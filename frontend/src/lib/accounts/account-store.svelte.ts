import { Events } from "@wailsio/runtime"
import {
	accountBackend,
	AccountCopyField,
	AccountDetailsSection,
	FileState,
	ImportStatus,
	LaunchMethod,
	TagKind,
} from "../backend/bridge"
import type {
	AccountCursor,
	AccountLaunchFailure,
	AccountView,
	AvatarHeadshotView,
	Backup,
	ImportPreview,
	LaunchInput,
	LaunchResult,
	TagView,
	OnlineStatus,
	VaultState,
} from "../backend/bridge"
import { accountFromView, accountWithOnlineStatus, emptyAccount } from "./account-model"
import type { Account } from "./account-model"
import { AccountProfileState } from "./account-profile-state.svelte"
import type { KeptPageData } from "./account-scope"
import { isValidTagName, tagNameError } from "./tag-name"
import type { NotificationCenter } from "../notifications/notification-center.svelte"
import { notifyCopied } from "../shared/clipboard"
import { coalesce } from "../shared/coalesce"
import { errorMessage } from "../shared/errors"
import { detailsKeepMs } from "../shared/freshness"
import { robloxUserProfileUrl } from "../shared/roblox-pages"

const operationError = "The operation failed."

// launchFailureText gives each reason once, after the accounts that it stopped.
// A reason that stopped every account needs no names.
function launchFailureText(
	failures: AccountLaunchFailure[],
	selected: Account[],
): string {
	const usernames = new Map(
			selected.map((account) => [account.id, `@${account.username}`]),
		),
		accountsByMessage = Map.groupBy(failures, (failure) => failure.message)
	return [...accountsByMessage]
		.map(([message, stopped]) =>
			stopped.length === selected.length
				? message
				: `${stopped.map((failure) => usernames.get(failure.accountId)).join(", ")}: ${message}`,
		)
		.join("\n")
}

export class AccountStore {
	accounts = $state<Account[]>([])
	tags = $state<TagView[]>([])
	selectedAccountIds = $state<number[]>([])
	// isSelectingAccounts shows the selection checkboxes while a single
	// account is selected, so that a click adds an account instead of
	// replacing the selection.
	isSelectingAccounts = $state(false)
	query = $state("")
	selectedTagIds = $state<number[]>([])
	vault = $state<VaultState>({
		automaticUnlock: false,
		automaticUnlockRecovery: false,
		fileState: FileState.$zero,
		initialized: false,
		lastPasswordCheckedAt: "",
		migrationAvailable: false,
		passwordReminderDue: false,
		passwordCheckIntervalDays: 30,
		unlocked: false,
		validAutomaticUnlock: false,
	})
	busy = $state(false)
	copying = $state(false)
	launchInput = $state<LaunchInput>(emptyLaunchInput())
	launchDataEnabled = $state(false)
	launching = $state(false)
	copyingLaunchOptions = $state(false)
	reactivatingAccountId = $state<number | null>(null)
	checkingAccountId = $state<number | null>(null)
	refreshing = $state(false)
	onlineStatusesRefreshedAt = 0
	error = $state("")
	errorTitle = $state("")
	accountListError = $state("")
	nextCursor = $state<AccountCursor | null>(null)
	accountTotal = $state(0)
	loadingAccounts = $state(false)
	loadingMore = $state(false)

	readonly #avatarUrls = new Map<number, string>()
	readonly #onlineStatuses = new Map<number, OnlineStatus>()
	readonly #onlineStatusVersions = new Map<number, number>()
	readonly #onlineStatusRequests = new Map<
		number,
		ReturnType<typeof accountBackend.GetAccountOnlineStatuses>
	>()
	readonly #avatarRequests = new Map<
		number,
		ReturnType<typeof accountBackend.GetAvatarHeadshots>
	>()
	#remoteDataVersion = 0
	#accountListVersion = 0
	readonly #profiles = new Map<number, AccountProfileState>()
	// Each kept entry has a timer that removes it once it is older than the
	// keep time, so that no page data stays in memory longer.
	readonly #keptPageDataByAccountId = new Map<
		number,
		Map<string, { kept: KeptPageData<unknown>; expiryTimer: number }>
	>()
	#onlineStatusRequest = 0
	#filterTimer = 0
	#importSummary: { created: number; updated: number } | null = null

	constructor(private readonly notifications: NotificationCenter) {}

	async copyAccountFields(
		accountIds: number[],
		field: AccountCopyField,
	): Promise<boolean> {
		const labels = {
			[AccountCopyField.CopyDisplayName]: "Display name",
			[AccountCopyField.CopyUsername]: "Username",
			[AccountCopyField.CopyUserID]: "User ID",
			[AccountCopyField.CopyCookie]: "Cookie",
			[AccountCopyField.$zero]: "Account field",
		}
		return this.copyToClipboard(
			() => accountBackend.CopyAccountFields(accountIds, field),
			accountIds.length > 1
				? `${labels[field]} copied for ${accountIds.length} accounts, one per line.`
				: `${labels[field]} copied to clipboard.`,
		)
	}

	async copyAccountProfileLinks(accountIds: number[]): Promise<boolean> {
		const profileLinks = this.accounts
			.filter((account) => accountIds.includes(account.id))
			.map((account) => robloxUserProfileUrl(account.userId))
		return this.copyToClipboard(
			() => navigator.clipboard.writeText(profileLinks.join("\n")),
			profileLinks.length > 1
				? `Profile link copied for ${profileLinks.length} accounts, one per line.`
				: "Profile link copied to clipboard.",
		)
	}

	async copyAccountImage(imageUrl: string, urlOnly: boolean): Promise<boolean> {
		return this.copyToClipboard(
			() =>
				urlOnly
					? navigator.clipboard.writeText(imageUrl)
					: navigator.clipboard.write([
							new ClipboardItem({
								"image/png": this.loadClipboardImage(imageUrl),
							}),
						]),
			urlOnly ? "Image URL copied to clipboard." : "Image copied to clipboard.",
		)
	}

	private async loadClipboardImage(imageUrl: string): Promise<Blob> {
		const response = await fetch(imageUrl, {
			credentials: "omit",
			signal: AbortSignal.timeout(15_000),
		})
		if (!response.ok) {
			throw new Error("Could not load the image. Try again.")
		}
		const image = await response.blob()
		if (image.type !== "image/png") {
			throw new Error("The image is not a PNG.")
		}
		if (!this.vault.unlocked) throw new Error("The vault is locked.")
		return image
	}

	private async copyToClipboard(
		action: () => Promise<void>,
		message: string,
	): Promise<boolean> {
		if (this.copying || !this.vault.unlocked) return false
		this.copying = true
		this.error = ""
		try {
			await action()
			if (!this.vault.unlocked) return false
			notifyCopied(this.notifications, message)
			return true
		} catch (error) {
			if (this.vault.unlocked)
				this.#setError("Not copied", errorMessage(error, operationError))
			return false
		} finally {
			this.copying = false
		}
	}

	get selectedAccountId(): number | null {
		return this.selectedAccountIds[0] ?? null
	}

	get multipleSelected(): boolean {
		return this.selectedAccountIds.length > 1
	}

	get selectedAccounts(): Account[] {
		const selected = new Set(this.selectedAccountIds)
		return this.accounts.filter((account) => selected.has(account.id))
	}

	get selectedAccount(): Account {
		return (
			this.accounts.find((account) => account.id === this.selectedAccountId) ??
			emptyAccount
		)
	}

	get favoriteTag(): TagView | null {
		return this.tags.find((tag) => tag.kind === TagKind.TagKindFavorite) ?? null
	}

	get customTags(): TagView[] {
		return this.tags.filter((tag) => tag.kind === TagKind.TagKindCustom)
	}

	getAccountProfile(accountId: number): AccountProfileState {
		let profile = this.#profiles.get(accountId)
		if (!profile) {
			profile = new AccountProfileState(accountId, this)
			this.#profiles.set(accountId, profile)
		}
		return profile
	}

	// readKeptPageData also removes an expired entry, in case its timer was
	// delayed.
	readKeptPageData(
		accountId: number,
		pageName: string,
	): KeptPageData<unknown> | null {
		const entry = this.#keptPageDataByAccountId.get(accountId)?.get(pageName)
		if (entry && Date.now() - entry.kept.fetchedAt < detailsKeepMs) {
			return entry.kept
		}
		this.forgetPageData(accountId, pageName)
		return null
	}

	// remoteDataVersion changes each time the vault locks.
	get remoteDataVersion(): number {
		return this.#remoteDataVersion
	}

	// keepPageData replaces what the page kept before. It keeps nothing for a
	// removed account, or when the vault locked after the page opened, because a
	// page can close only after the vault is unlocked again.
	keepPageData(
		accountId: number,
		pageName: string,
		kept: KeptPageData<unknown>,
		openedInRemoteDataVersion: number,
	): void {
		this.forgetPageData(accountId, pageName)
		const keepMs = kept.fetchedAt + detailsKeepMs - Date.now()
		if (
			keepMs <= 0 ||
			openedInRemoteDataVersion !== this.#remoteDataVersion ||
			!this.vault.unlocked ||
			!this.accounts.some((account) => account.id === accountId)
		) {
			return
		}
		let keptByPageName = this.#keptPageDataByAccountId.get(accountId)
		if (!keptByPageName) {
			keptByPageName = new Map()
			this.#keptPageDataByAccountId.set(accountId, keptByPageName)
		}
		keptByPageName.set(pageName, {
			kept,
			expiryTimer: window.setTimeout(
				() => this.forgetPageData(accountId, pageName),
				keepMs,
			),
		})
	}

	forgetPageData(accountId: number, pageName: string): void {
		const keptByPageName = this.#keptPageDataByAccountId.get(accountId),
			entry = keptByPageName?.get(pageName)
		if (!keptByPageName || !entry) return
		window.clearTimeout(entry.expiryTimer)
		keptByPageName.delete(pageName)
		if (keptByPageName.size === 0) this.#keptPageDataByAccountId.delete(accountId)
	}

	#forgetAccountPageData(accountId: number): void {
		for (const entry of this.#keptPageDataByAccountId.get(accountId)?.values() ??
			[]) {
			window.clearTimeout(entry.expiryTimer)
		}
		this.#keptPageDataByAccountId.delete(accountId)
	}

	mount(): () => void {
		const refresh = () => void this.refreshAccounts(),
			removeListeners = [
				Events.On("account:added", refresh),
				Events.On("account:updated", refresh),
				Events.On("account:removed", (event) => {
					this.#removeProfile(event.data.accountId)
					refresh()
				}),
				Events.On("account:session-state-changed", refresh),
				Events.On("tag:changed", refresh),
				Events.On("vault:credential-backup-changed", (event) => {
					if (!this.vault.unlocked) return
					const message: string = event.data.message
					if (message) {
						this.notifications.show({
							id: "credential-backup",
							title: "Cookie saved, backups need attention",
							tone: "warning",
							message,
							durationMs: 0,
						})
					} else {
						this.notifications.dismiss("credential-backup")
					}
				}),
				Events.On("vault:locked", () => {
					this.resetLockedState()
				}),
			]

		void this.initialize()

		return () => {
			removeListeners.forEach((remove) => {
				remove()
			})
			window.clearTimeout(this.#filterTimer)
			this.resetLockedState()
		}
	}

	setQuery(value: string): void {
		if (this.query === value) return
		this.query = value
		this.invalidateAccountList()
		window.clearTimeout(this.#filterTimer)
		this.#filterTimer = window.setTimeout(() => void this.refreshAccounts(), 150)
	}

	toggleSelectedTag(tagId: number): void {
		if (tagId <= 0) {
			return
		}
		this.selectedTagIds = this.selectedTagIds.includes(tagId)
			? this.selectedTagIds.filter((selectedTagId) => selectedTagId !== tagId)
			: [...this.selectedTagIds, tagId]
		this.invalidateAccountList()
		void this.refreshAccounts()
	}

	clearSelectedTags(): void {
		if (this.selectedTagIds.length === 0) {
			return
		}
		this.selectedTagIds = []
		this.invalidateAccountList()
		void this.refreshAccounts()
	}

	private invalidateAccountList(): void {
		this.#accountListVersion++
		this.nextCursor = null
		this.loadingMore = false
		this.loadingAccounts = this.vault.unlocked
	}

	clearError(): void {
		this.error = ""
	}

	clearJoinTarget(): void {
		Object.assign(this.launchInput, {
			method: LaunchMethod.MethodPlace,
			placeId: "",
			serverId: "",
			link: "",
			user: "",
			resolveCurrentGame: false,
		})
	}

	selectAccount(accountId: number): void {
		this.selectedAccountIds = accountId > 0 ? [accountId] : []
	}

	get isAccountSelectionShown(): boolean {
		return this.isSelectingAccounts || this.multipleSelected
	}

	get areAllAccountsSelected(): boolean {
		return (
			this.accounts.length > 0 &&
			this.accounts.every((account) =>
				this.selectedAccountIds.includes(account.id),
			)
		)
	}

	// toggleAllAccounts selects every listed account, or keeps only the top
	// selected account when every account is selected, because every page
	// works with a selected account.
	toggleAllAccounts(): void {
		if (this.areAllAccountsSelected) {
			const topAccount = this.accounts[0]
			if (topAccount) this.selectedAccountIds = [topAccount.id]
		} else this.selectedAccountIds = this.accounts.map((account) => account.id)
	}

	reduceSelectionToTopAccount(): void {
		this.isSelectingAccounts = false
		if (!this.multipleSelected) return
		const topAccount = this.accounts.find((account) =>
			this.selectedAccountIds.includes(account.id),
		)
		if (topAccount) this.selectedAccountIds = [topAccount.id]
	}

	// toggleAccount keeps the last selected account selected, because every page
	// works with the selected account.
	toggleAccount(accountId: number): void {
		if (!this.selectedAccountIds.includes(accountId)) {
			this.selectedAccountIds = [...this.selectedAccountIds, accountId]
		} else if (this.multipleSelected) {
			this.selectedAccountIds = this.selectedAccountIds.filter(
				(id) => id !== accountId,
			)
		}
	}

	async initialize(): Promise<void> {
		try {
			this.vault = await accountBackend.GetVaultState()
			if (
				this.vault.unlocked &&
				this.vault.fileState === FileState.FileStateReady
			) {
				await this.refreshAccounts()
			}
		} catch (error) {
			this.#setError("Accounts not loaded", errorMessage(error, operationError))
		}
	}

	#setError(title: string, message: string): void {
		this.errorTitle = title
		this.error = message
	}

	// failureTitle is read when the action fails, so that an action with several
	// steps names the step that failed.
	async #runBusy(
		failureTitle: string | (() => string),
		action: () => Promise<void>,
	): Promise<boolean> {
		if (this.busy) {
			return false
		}
		this.busy = true
		this.error = ""
		try {
			await action()
			return true
		} catch (error) {
			this.#setError(
				typeof failureTitle === "function" ? failureTitle() : failureTitle,
				errorMessage(error, operationError),
			)
			return false
		} finally {
			this.busy = false
		}
	}

	async unlockVault(password: string, automaticUnlock: boolean): Promise<boolean> {
		if (!password) {
			return false
		}

		let failedStepTitle = "Vault not unlocked"
		return this.#runBusy(
			() => failedStepTitle,
			async () => {
				await accountBackend.UnlockVault(password)
				this.vault = await accountBackend.GetVaultState()
				await this.refreshAccounts()
				failedStepTitle = automaticUnlock
					? "Automatic unlock not turned on"
					: "Automatic unlock not turned off"
				await accountBackend.SetAutomaticUnlock(automaticUnlock)
				this.vault = await accountBackend.GetVaultState()
			},
		)
	}

	async createVault(
		password: string,
		confirmation: string,
		hint: string,
		automaticUnlock: boolean,
	): Promise<boolean> {
		return this.#runBusy("Vault not created", async () => {
			await accountBackend.CreateVault(
				password,
				confirmation,
				hint,
				automaticUnlock,
			)
			this.vault = await accountBackend.GetVaultState()
			await this.refreshAccounts()
		})
	}

	async lockVault(): Promise<void> {
		if (!this.vault.unlocked) {
			return
		}

		await this.#runBusy("Vault not locked", async () => {
			await accountBackend.LockVault()
			this.resetLockedState()
		})
	}

	async checkVaultPassword(password: string): Promise<boolean> {
		if (!password) {
			return false
		}
		return this.#runBusy("Password not checked", async () => {
			await accountBackend.CheckVaultPassword(password)
			this.vault = await accountBackend.GetVaultState()
		})
	}

	async dismissPasswordReminder(): Promise<boolean> {
		return this.#runBusy("Reminder not dismissed", async () => {
			await accountBackend.DismissPasswordReminder()
			this.vault = await accountBackend.GetVaultState()
		})
	}

	async setPasswordCheckIntervalDays(days: number): Promise<void> {
		await this.#runBusy("Setting not saved", async () => {
			await accountBackend.SetPasswordCheckIntervalDays(days)
			this.vault = await accountBackend.GetVaultState()
		})
	}

	async setAutomaticUnlock(enabled: boolean): Promise<void> {
		if (!this.vault.unlocked) {
			return
		}
		await this.#runBusy(
			enabled
				? "Automatic unlock not turned on"
				: "Automatic unlock not turned off",
			async () => {
				await accountBackend.SetAutomaticUnlock(enabled)
				this.vault = await accountBackend.GetVaultState()
			},
		)
	}

	async changeVaultPassword(
		currentPassword: string,
		newPassword: string,
		confirmation: string,
		hint: string,
		automaticUnlock: boolean,
	): Promise<boolean> {
		return this.#runBusy("Password not changed", async () => {
			await accountBackend.ChangeVaultPassword(
				currentPassword,
				newPassword,
				confirmation,
				hint,
				automaticUnlock,
			)
			this.vault = await accountBackend.GetVaultState()
			if (this.vault.fileState === FileState.FileStateReady) {
				await this.refreshAccounts()
			}
		})
	}

	async listBackups(): Promise<Backup[]> {
		try {
			return (await accountBackend.ListBackups()) ?? []
		} catch (error) {
			this.#setError("Backups not loaded", errorMessage(error, operationError))
			return []
		}
	}

	async restoreBackup(name: string, password: string): Promise<boolean> {
		return this.#runBusy("Backup not restored", async () => {
			await accountBackend.RestoreBackup(name, password)
			this.vault = await accountBackend.GetVaultState()
		})
	}

	async resetVault(confirmation: string): Promise<boolean> {
		return this.#runBusy("Vault not reset", async () => {
			await accountBackend.ResetVault(confirmation)
			this.vault = await accountBackend.GetVaultState()
		})
	}

	async migrateLegacyVault(password: string): Promise<boolean> {
		return this.#runBusy("Vault not moved", async () => {
			await accountBackend.MigrateLegacyVault(password)
			this.vault = await accountBackend.GetVaultState()
			await this.refreshAccounts()
		})
	}

	async setAsideLegacyVault(confirmation: string): Promise<boolean> {
		return this.#runBusy("Old vault not set aside", async () => {
			await accountBackend.SetAsideLegacyVault(confirmation)
			this.vault = await accountBackend.GetVaultState()
		})
	}

	async refreshAccountList(): Promise<void> {
		if (!this.vault.unlocked || this.refreshing) return
		this.refreshing = true
		this.error = ""
		try {
			await this.refreshAccounts()
			if (!(await this.refreshOnlineStatuses())) {
				this.#setError(
					"Online status not updated",
					"Could not refresh online status. Try again.",
				)
			}
		} finally {
			this.refreshing = false
		}
	}

	async refreshAccounts(): Promise<void> {
		if (this.vault.unlocked) await this.#refreshAccountList()
	}

	#refreshingAccounts = false

	readonly #refreshAccountList = coalesce(async () => {
		if (!this.vault.unlocked) return
		this.#refreshingAccounts = true
		try {
			await this.performRefresh()
		} finally {
			this.#refreshingAccounts = false
		}
	})

	private async performRefresh(): Promise<void> {
		this.invalidateAccountList()
		const version = this.#accountListVersion,
			search = this.query,
			selectedTagIds = [...this.selectedTagIds]
		try {
			const targetCount = Math.max(this.accounts.length, 10),
				tagRecords = await accountBackend.ListTags()
			if (version !== this.#accountListVersion || !this.vault.unlocked) return
			this.tags = [...(tagRecords ?? [])].sort(compareTags)
			const availableTagIds = new Set(this.tags.map((tag) => tag.id))
			const tagIds = selectedTagIds.filter((tagId) => availableTagIds.has(tagId))
			this.selectedTagIds = tagIds
			let cursor: AccountCursor | null = null,
				total = 0
			const records: AccountView[] = []
			const loadPage = async (): Promise<void> => {
				const page = await accountBackend.ListAccounts({
					cursor,
					search,
					tagIds,
				})
				if (version !== this.#accountListVersion || !this.vault.unlocked) return
				records.push(...(page.accounts ?? []))
				cursor = page.nextCursor ?? null
				total = page.total
				if (cursor && records.length < targetCount) {
					await loadPage()
				}
			}
			await loadPage()
			if (version !== this.#accountListVersion || !this.vault.unlocked) return
			this.nextCursor = cursor
			this.accountTotal = total
			this.accounts = records.map((record) => this.createAccount(record))
			const availableIds = new Set(this.accounts.map((account) => account.id))
			this.selectedAccountIds = this.selectedAccountIds.filter((id) =>
				availableIds.has(id),
			)
			if (this.selectedAccountIds.length === 0) {
				this.selectAccount(this.accounts[0]?.id ?? 0)
			}

			this.accountListError = ""

			const userIDs = records.map((record) => record.robloxUserId)
			void this.refreshAvatarHeadshots(userIDs)
		} catch (error) {
			if (version !== this.#accountListVersion || !this.vault.unlocked) return
			this.accountListError = errorMessage(error, operationError)
		} finally {
			if (version === this.#accountListVersion) this.loadingAccounts = false
		}
	}

	async loadMore(): Promise<void> {
		if (!this.nextCursor || this.loadingMore || this.#refreshingAccounts) {
			return
		}
		this.loadingMore = true
		const version = this.#accountListVersion,
			cursor = this.nextCursor
		try {
			const page = await accountBackend.ListAccounts({
					cursor,
					search: this.query,
					tagIds: [...this.selectedTagIds],
				}),
				records = page.accounts ?? []
			if (
				version !== this.#accountListVersion ||
				cursor !== this.nextCursor ||
				!this.vault.unlocked
			)
				return
			this.accounts = [
				...this.accounts,
				...records.map((record) => this.createAccount(record)),
			]
			this.nextCursor = page.nextCursor ?? null
			this.accountTotal = page.total
			void this.refreshAvatarHeadshots(
				records.map((record) => record.robloxUserId),
			)
		} catch (error) {
			if (version !== this.#accountListVersion || !this.vault.unlocked) return
			this.#setError("Accounts not loaded", errorMessage(error, operationError))
		} finally {
			if (version === this.#accountListVersion) this.loadingMore = false
		}
	}

	async moveAccount(
		accountId: number,
		targetId: number,
		afterTarget: boolean,
	): Promise<void> {
		if (this.busy || this.multipleSelected || accountId === targetId) {
			return
		}

		const previous = [...this.accounts],
			next = [...this.accounts],
			sourceIndex = next.findIndex((account) => account.id === accountId)
		if (sourceIndex < 0) {
			return
		}
		const [moved] = next.splice(sourceIndex, 1)
		let targetIndex = next.findIndex((account) => account.id === targetId)
		if (targetIndex < 0) {
			return
		}
		if (afterTarget) {
			targetIndex++
		}
		next.splice(targetIndex, 0, moved)
		if (next.every((account, index) => account.id === previous[index]?.id)) {
			return
		}

		this.accounts = next
		this.busy = true
		this.error = ""
		try {
			const movedIndex = next.findIndex((account) => account.id === accountId)
			await accountBackend.MoveAccount(
				accountId,
				next[movedIndex - 1]?.id ?? null,
				next[movedIndex + 1]?.id ?? null,
			)
			await this.refreshAccounts()
		} catch (error) {
			this.accounts = previous
			this.#setError("Account not moved", errorMessage(error, operationError))
		} finally {
			this.busy = false
		}
	}

	async validateCookies(cookieInput: string): Promise<ImportPreview | null> {
		if (this.busy) {
			return null
		}
		if (!cookieInput.trim()) {
			this.#setError(
				"Cookies not checked",
				"Enter at least one .ROBLOSECURITY cookie.",
			)
			return null
		}

		this.busy = true
		this.error = ""
		try {
			const preview = await accountBackend.CheckCookies(cookieInput),
				items = preview.items ?? []
			preview.items = items
			return preview
		} catch (error) {
			this.#setError("Cookies not checked", errorMessage(error, operationError))
			return null
		} finally {
			this.busy = false
		}
	}

	async saveValidatedCookies(
		batchId: string,
		selectedIndexes: number[],
	): Promise<boolean> {
		if (this.busy || !batchId || selectedIndexes.length < 1) {
			return false
		}

		this.busy = true
		this.error = ""
		try {
			const saveResult = await accountBackend.SaveValidatedCookies(
					batchId,
					selectedIndexes,
				),
				items = saveResult.items ?? [],
				saved = items.filter(
					(savedItem) =>
						savedItem.status === ImportStatus.ImportCreated ||
						savedItem.status === ImportStatus.ImportUpdated,
				),
				duplicates = items.filter(
					(savedItem) => savedItem.status === ImportStatus.ImportDuplicate,
				),
				failed = items.filter(
					(savedItem) => savedItem.status === ImportStatus.ImportFailed,
				)

			if (saved.length > 0) {
				this.recordImportSummary(saved.map((savedItem) => savedItem.status))
				this.selectAccount(saved.at(-1)?.account.id ?? 0)
				await this.refreshAccounts()
			}

			if (saved.length === selectedIndexes.length) {
				return true
			}
			if (failed.length > 0) {
				this.#setError(
					"Accounts not saved",
					`Could not save ${failed.length} ${failed.length === 1 ? "account" : "accounts"}. Check the cookies again.`,
				)
			} else if (duplicates.length > 0) {
				this.#setError(
					"Accounts not saved",
					`${duplicates.length} ${duplicates.length === 1 ? "account is" : "accounts are"} already in the vault. Their cookies did not change.`,
				)
			}
			return false
		} catch (error) {
			this.#setError("Accounts not saved", errorMessage(error, operationError))
			return false
		} finally {
			this.busy = false
		}
	}

	private recordImportSummary(statuses: ImportStatus[]): void {
		const created = statuses.filter(
				(status) => status === ImportStatus.ImportCreated,
			).length,
			updated = statuses.filter(
				(status) => status === ImportStatus.ImportUpdated,
			).length
		this.#importSummary = {
			created: (this.#importSummary?.created ?? 0) + created,
			updated: (this.#importSummary?.updated ?? 0) + updated,
		}
	}

	consumeImportSummary(): { created: number; updated: number } | null {
		const summary = this.#importSummary
		this.#importSummary = null
		return summary
	}

	async discardValidatedCookies(batchId: string): Promise<void> {
		if (!batchId) {
			return
		}
		try {
			await accountBackend.DiscardValidatedCookies(batchId)
		} catch {
			// The backend discards a validated batch on its own after 10 minutes.
		}
	}

	async createTag(name: string, accountId: number | null): Promise<TagView | null> {
		if (this.busy) {
			return null
		}
		if (!isValidTagName(name)) {
			this.#setError("Tag not created", tagNameError(name))
			return null
		}

		this.busy = true
		this.error = ""
		try {
			const tag = await accountBackend.CreateTag(name)
			if (accountId !== null) {
				await accountBackend.SetAccountsTag([accountId], tag.id, true)
			}
			await this.refreshAccounts()
			return tag
		} catch (error) {
			this.#setError("Tag not created", errorMessage(error, operationError))
			return null
		} finally {
			this.busy = false
		}
	}

	async removeTag(tagId: number): Promise<void> {
		if (tagId <= 0) {
			return
		}

		await this.#runBusy("Tag not deleted", async () => {
			await accountBackend.RemoveTag(tagId)
			this.selectedTagIds = this.selectedTagIds.filter(
				(selectedTagId) => selectedTagId !== tagId,
			)
			this.invalidateAccountList()
			await this.refreshAccounts()
		})
	}

	async setAccountsTag(
		accountIds: number[],
		tag: TagView,
		selected: boolean,
	): Promise<void> {
		if (accountIds.length === 0 || accountIds.includes(0)) {
			return
		}

		await this.#runBusy("Tags not changed", async () => {
			await accountBackend.SetAccountsTag(accountIds, tag.id, selected)
			await this.refreshAccounts()
		})
	}

	async refreshModeration(accountId: number): Promise<void> {
		if (this.checkingAccountId !== null) return
		const version = this.#remoteDataVersion
		this.checkingAccountId = accountId
		this.error = ""
		try {
			await accountBackend.CheckAccount(accountId)
			if (version === this.#remoteDataVersion) await this.refreshAccounts()
		} catch (error) {
			if (version === this.#remoteDataVersion) {
				this.#setError(
					"Account not checked",
					errorMessage(error, "Could not check this account. Try again."),
				)
			}
		} finally {
			if (this.checkingAccountId === accountId) this.checkingAccountId = null
		}
	}

	async reactivateAccount(accountId: number): Promise<void> {
		const account = this.accounts.find((listed) => listed.id === accountId)
		if (!account || this.reactivatingAccountId !== null) return
		const version = this.#remoteDataVersion
		this.reactivatingAccountId = accountId
		try {
			await accountBackend.ReactivateAccount(accountId)
			if (version !== this.#remoteDataVersion) return
			this.notifications.show({
				id: `account-reactivated-${accountId}`,
				title: "Account reactivated",
				tone: "success",
				message: `@${account.username} can use Roblox again.`,
			})
			await this.refreshAccounts()
		} catch (error) {
			if (version !== this.#remoteDataVersion) return
			this.notifications.show({
				id: `account-reactivated-${accountId}`,
				title: "Account not reactivated",
				tone: "error",
				message: errorMessage(
					error,
					"Roblox did not reactivate this account. Try again.",
				),
				actions: [
					{
						label: "Try again",
						onClick: () => this.reactivateAccount(accountId),
					},
				],
			})
		} finally {
			if (this.reactivatingAccountId === accountId)
				this.reactivatingAccountId = null
		}
	}

	async removeAccount(accountId: number): Promise<boolean> {
		if (accountId === 0) {
			return false
		}

		return this.#runBusy("Account not removed", async () => {
			await accountBackend.RemoveAccount(accountId)
			this.#removeProfile(accountId)
			await this.refreshAccounts()
		})
	}

	async launchSelectedAccounts(): Promise<void> {
		await this.performLaunchAction(false)
	}

	async copyLaunchOptions(): Promise<boolean> {
		return this.performLaunchAction(true)
	}

	private async performLaunchAction(copyOptions: boolean): Promise<boolean> {
		const selected = this.selectedAccounts,
			accountIds = selected.map((account) => account.id)
		if (accountIds.length === 0 || this.launching || !this.vault.unlocked) {
			return false
		}

		this.launching = true
		this.copyingLaunchOptions = copyOptions
		this.error = ""
		try {
			const input = {
				...this.launchInput,
				launchData: this.launchDataEnabled ? this.launchInput.launchData : "",
			}
			if (copyOptions) await accountBackend.CopyLaunchOptions(accountIds, input)
			else {
				const launchResult = await accountBackend.LaunchAccounts(
					accountIds,
					input,
				)
				if (!this.vault.unlocked) return false
				return this.showLaunchResult(launchResult, selected)
			}
			return this.vault.unlocked
		} catch (error) {
			if (this.vault.unlocked) {
				this.#setError(
					copyOptions ? "Not copied" : "Roblox not launched",
					errorMessage(error, operationError),
				)
			}
			return false
		} finally {
			this.launching = false
			this.copyingLaunchOptions = false
		}
	}

	private showLaunchResult(launchResult: LaunchResult, selected: Account[]): boolean {
		const failures = launchResult.failures ?? [],
			launched = launchResult.launched?.length ?? 0
		this.#setError("Roblox not launched", launchFailureText(failures, selected))
		// When no account launched, the error already says everything.
		if (selected.length > 1 && launched > 0) {
			this.notifications.show({
				id: "batch-launch",
				title: launchResult.canceled
					? "Launch stopped"
					: "Account launch complete",
				tone:
					failures.length > 0
						? "error"
						: launchResult.canceled
							? "warning"
							: "success",
				message: `Launch requested for ${launched} of ${selected.length} accounts.${failures.length > 0 ? ` ${failures.length} failed. See the error details.` : ""}`,
			})
		}
		return !launchResult.canceled && failures.length === 0
	}

	private createAccount(record: AccountView): Account {
		return accountFromView(
			record,
			this.#avatarUrls.get(record.robloxUserId) ?? "",
			this.#onlineStatuses.get(record.robloxUserId),
		)
	}

	// refreshOnlineStatuses returns false when the read fails. The app also
	// refreshes on its own, so only a caller that the user started reports it.
	async refreshOnlineStatuses(accountId: number | null = null): Promise<boolean> {
		if (!this.vault.unlocked) return true
		const key = accountId ?? 0,
			pending = this.#onlineStatusRequests.get(key)
		if (pending) {
			return pending.then(
				() => true,
				() => false,
			)
		}
		const version = this.#remoteDataVersion,
			sequence = ++this.#onlineStatusRequest,
			request = accountBackend.GetAccountOnlineStatuses(accountId)
		this.#onlineStatusRequests.set(key, request)
		try {
			const onlineStatuses = (await request) ?? []
			if (version !== this.#remoteDataVersion || !this.vault.unlocked) return true
			this.installOnlineStatuses(onlineStatuses, sequence)
			if (accountId === null) this.onlineStatusesRefreshedAt = Date.now()
			return true
		} catch {
			return version !== this.#remoteDataVersion || !this.vault.unlocked
		} finally {
			if (this.#onlineStatusRequests.get(key) === request) {
				this.#onlineStatusRequests.delete(key)
			}
		}
	}

	private installOnlineStatuses(
		onlineStatuses: OnlineStatus[],
		sequence: number,
	): void {
		for (const onlineStatus of onlineStatuses) {
			if ((this.#onlineStatusVersions.get(onlineStatus.userId) ?? 0) > sequence)
				continue
			this.#onlineStatuses.set(onlineStatus.userId, onlineStatus)
			this.#onlineStatusVersions.set(onlineStatus.userId, sequence)
		}
		this.accounts = this.accounts.map((account) => {
			const onlineStatus = this.#onlineStatuses.get(Number(account.userId))
			return onlineStatus
				? accountWithOnlineStatus(account, onlineStatus)
				: account
		})
	}

	// verifyVoiceSuspension reads the voice chat status of an account again and
	// reports whether Roblox answered. The backend refreshes the account list
	// when the suspension changed.
	async verifyVoiceSuspension(accountId: number): Promise<boolean> {
		if (!this.vault.unlocked) return false
		try {
			const snapshot = await accountBackend.GetAccountInfo(
				accountId,
				AccountDetailsSection.DetailsSectionVoiceChat,
			)
			return snapshot.isComplete
		} catch {
			return false
		}
	}

	async refreshAccountAvatar(accountId: number): Promise<void> {
		const account = this.accounts.find(
			(listedAccount) => listedAccount.id === accountId,
		)
		if (!account || !this.vault.unlocked) return
		await this.refreshAvatarHeadshots([Number(account.userId)], true)
	}

	private async refreshAvatarHeadshots(
		userIds: number[],
		force = false,
	): Promise<void> {
		const version = this.#remoteDataVersion,
			requests = this.getAvatarRequests(userIds, force)
		if (requests.size === 0) return
		let headshots
		try {
			headshots = (await Promise.all(requests)).flatMap(
				(headshotBatch) => headshotBatch ?? [],
			)
		} catch {
			if (force) {
				throw new Error(
					"Could not refresh the profile image. Refresh to try again.",
				)
			}
			return
		} finally {
			for (const userId of userIds) {
				const pending = this.#avatarRequests.get(userId)
				if (pending && requests.has(pending)) {
					this.#avatarRequests.delete(userId)
				}
			}
		}
		if (version !== this.#remoteDataVersion || !this.vault.unlocked) return
		this.installHeadshots(headshots)
		if (
			force &&
			!headshots.some((headshot) => headshot.robloxUserId === userIds[0])
		) {
			throw new Error(
				"The profile image is not available yet. Refresh to try again.",
			)
		}
	}

	private getAvatarRequests(
		userIds: number[],
		force: boolean,
	): Set<ReturnType<typeof accountBackend.GetAvatarHeadshots>> {
		const requests = new Set<
				ReturnType<typeof accountBackend.GetAvatarHeadshots>
			>(),
			missing: number[] = []
		for (const userId of userIds) {
			const pending = this.#avatarRequests.get(userId)
			if (pending) requests.add(pending)
			else if (force || !this.#avatarUrls.has(userId)) missing.push(userId)
		}
		if (missing.length > 0) {
			const request = accountBackend.GetAvatarHeadshots(missing)
			requests.add(request)
			for (const userId of missing) this.#avatarRequests.set(userId, request)
		}
		return requests
	}

	private installHeadshots(headshots: AvatarHeadshotView[]): void {
		for (const headshot of headshots) {
			this.#avatarUrls.set(headshot.robloxUserId, headshot.imageUrl)
		}

		this.accounts = this.accounts.map((account) => ({
			...account,
			avatarUrl:
				this.#avatarUrls.get(Number(account.userId)) ?? account.avatarUrl,
		}))
	}

	private resetLockedState(): void {
		this.notifications.dismiss("credential-backup")
		this.#remoteDataVersion++
		this.vault.unlocked = false
		window.clearTimeout(this.#filterTimer)
		this.invalidateAccountList()
		this.launchInput = emptyLaunchInput()
		this.launchDataEnabled = false
		this.#clearProfiles()
		this.accounts = []
		this.tags = []
		this.selectedTagIds = []
		this.selectedAccountIds = []
		this.isSelectingAccounts = false
		this.nextCursor = null
		this.accountTotal = 0
		this.accountListError = ""
		this.#avatarUrls.clear()
		this.#onlineStatuses.clear()
		this.#onlineStatusVersions.clear()
		for (const request of new Set(this.#avatarRequests.values())) {
			void request.cancel()
		}
		this.#avatarRequests.clear()
		for (const request of this.#onlineStatusRequests.values()) void request.cancel()
		this.#onlineStatusRequests.clear()
		this.onlineStatusesRefreshedAt = 0
	}

	forgetAccountProfile(accountId: number): void {
		this.#profiles.get(accountId)?.dispose()
		this.#profiles.delete(accountId)
	}

	#removeProfile(accountId: number): void {
		this.forgetAccountProfile(accountId)
		this.#forgetAccountPageData(accountId)
	}

	#clearProfiles(): void {
		for (const profile of this.#profiles.values()) profile.dispose()
		this.#profiles.clear()
		for (const accountId of [...this.#keptPageDataByAccountId.keys()]) {
			this.#forgetAccountPageData(accountId)
		}
	}
}

function emptyLaunchInput(): LaunchInput {
	return {
		method: LaunchMethod.MethodPlace,
		placeId: "",
		serverId: "",
		link: "",
		user: "",
		resolveCurrentGame: false,
		teleport: false,
		directLaunch: false,
		playerPath: "",
		launchData: "",
	}
}

function compareTags(left: TagView, right: TagView): number {
	if (left.kind !== right.kind) {
		return left.kind === TagKind.TagKindFavorite ? -1 : 1
	}

	return left.name.localeCompare(right.name)
}
