import { Events } from "@wailsio/runtime"
import type { NotificationCenter } from "../notifications/notification-center.svelte"
import { accountBackend, Lifecycle, Mode, RuntimeStatus } from "../backend/bridge"
import type {
	BrowserSnapshot,
	CandidateState,
	SaveResult,
	ShutdownEffects,
} from "../backend/bridge"
import { coalesce } from "../shared/coalesce"
import { errorMessage } from "../shared/errors"

const browserOperationError = "The browser operation failed."

const emptySnapshot: BrowserSnapshot = {
	candidates: [],
	cleanup: [],
	revision: 0,
	runtime: {
		approximateBytes: 0,
		canCancel: false,
		downloadedBytes: 0,
		downloadTotalBytes: 0,
		downloadBytesPerSecond: 0,
		downloadEtaSeconds: null,
		installedBytes: 0,
		requiredVersion: "",
		status: RuntimeStatus.RuntimeMissing,
	},
	sessions: [],
}

export class BrowserStore {
	snapshot = $state<BrowserSnapshot>(emptySnapshot)
	loading = $state(false)
	error = $state("")
	errorTitle = $state("")
	#notifications: NotificationCenter | null = null
	#cleanupNotified = false
	#detachmentNotified = new Set<string>()
	#runtimeDamageNotified = false
	#runtimeDownloadPending = false
	#runtimeDownloadReplacing = false
	#runtimeViewCount = 0

	setError(title: string, message: string): void {
		this.errorTitle = title
		this.error = message
	}

	get runtimeReady(): boolean {
		return this.snapshot.runtime.status === RuntimeStatus.RuntimeReady
	}

	get runtimeDownloadActive(): boolean {
		return (
			this.#runtimeDownloadPending ||
			this.snapshot.runtime.status === RuntimeStatus.RuntimeDownloading ||
			this.snapshot.runtime.status === RuntimeStatus.RuntimeInstalling
		)
	}

	get loginSessions() {
		return (this.snapshot.sessions ?? []).filter(
			(session) => session.mode === Mode.ModeLogin,
		)
	}

	get activeLoginSessions() {
		return this.loginSessions.filter(
			(session) =>
				session.lifecycle !== Lifecycle.LifecycleClosed &&
				session.lifecycle !== Lifecycle.LifecycleFailed,
		)
	}

	get candidates(): CandidateState[] {
		return this.snapshot.candidates ?? []
	}

	trackRuntimeView(): () => void {
		this.#runtimeViewCount++
		return () => {
			this.#runtimeViewCount--
		}
	}

	mount(notifications: NotificationCenter): () => void {
		this.#notifications = notifications
		const remove = Events.On("browser:state-changed", () => void this.refresh())
		const removeLaunchFailure = Events.On("browser:launch-failed", (event) => {
			const { sessionId, message } = event.data as {
				sessionId: string
				message: string
			}
			notifications.show({
				id: `browser-launch-${sessionId}`,
				title: "Game not launched",
				tone: "error",
				message,
			})
		})
		void this.refresh()
		return () => {
			remove()
			removeLaunchFailure()
		}
	}

	readonly refresh = coalesce(async () => {
		try {
			const next = await accountBackend.GetBrowserState()
			this.snapshot = next
			this.#updateNotifications(next)
		} catch (error) {
			this.setError(
				"Browser status not loaded",
				errorMessage(error, browserOperationError),
			)
		}
	})

	#updateNotifications(next: BrowserSnapshot): void {
		this.#updateRuntimeDownloadNotification(next)
		this.#updateDetachmentNotifications(next)
		this.#updateRuntimeNotification(next)
		this.#updateCleanupNotification(next)
	}

	#updateRuntimeDownloadNotification(next: BrowserSnapshot): void {
		const active =
			next.runtime.status === RuntimeStatus.RuntimeDownloading ||
			next.runtime.status === RuntimeStatus.RuntimeInstalling
		if (active) {
			this.#runtimeDownloadPending = true
			return
		}
		if (!this.#runtimeDownloadPending) return
		const replacing = this.#runtimeDownloadReplacing
		this.#runtimeDownloadPending = false
		this.#runtimeDownloadReplacing = false
		if (this.#runtimeViewCount > 0) return
		if (next.runtime.status === RuntimeStatus.RuntimeReady && !next.runtime.error) {
			this.#notifications?.show({
				id: "browser-runtime-download",
				message: "Chrome for Testing is ready.",
				title: "Browser ready",
				tone: "success",
			})
		} else if (
			next.runtime.error &&
			next.runtime.status !== RuntimeStatus.RuntimeDamaged
		) {
			this.#notifications?.show({
				actions: [
					{
						label: "Try again",
						onClick: () => this.download(replacing),
					},
				],
				id: "browser-runtime-download",
				message: next.runtime.error,
				title: "Browser not downloaded",
				tone: "error",
			})
		}
	}

	#updateDetachmentNotifications(next: BrowserSnapshot): void {
		const sessionIds = new Set((next.sessions ?? []).map((session) => session.id))
		for (const sessionId of this.#detachmentNotified) {
			if (!sessionIds.has(sessionId)) this.#detachmentNotified.delete(sessionId)
		}
		for (const session of next.sessions ?? []) {
			if (
				session.mode === Mode.ModeSaved &&
				session.lifecycle !== Lifecycle.LifecycleFailed &&
				!session.attached &&
				session.error &&
				!this.#detachmentNotified.has(session.id)
			) {
				this.#detachmentNotified.add(session.id)
				this.#notifications?.show({
					actions: [
						{
							label: "Close browser",
							onClick: () => this.close(session.id),
						},
					],
					id: `browser-detached-${session.id}`,
					message: session.error,
					title: "Account browser detached",
					tone: "warning",
				})
			}
		}
	}

	#updateRuntimeNotification(next: BrowserSnapshot): void {
		if (
			next.runtime.status === RuntimeStatus.RuntimeDamaged &&
			!this.#runtimeDamageNotified
		) {
			this.#runtimeDamageNotified = true
			this.#notifications?.show({
				actions: [{ label: "Redownload", onClick: () => this.download(true) }],
				id: "browser-runtime-damaged",
				message: "The installed browser is damaged. Redownload it.",
				title: "Browser needs repair",
				tone: "warning",
			})
		} else if (next.runtime.status !== RuntimeStatus.RuntimeDamaged) {
			this.#runtimeDamageNotified = false
			this.#notifications?.dismiss("browser-runtime-damaged")
		}
	}

	#updateCleanupNotification(next: BrowserSnapshot): void {
		if ((next.cleanup ?? []).length > 0 && !this.#cleanupNotified) {
			this.#cleanupNotified = true
			this.#notifications?.show({
				actions: [
					{ label: "Try cleanup again", onClick: () => this.retryCleanup() },
				],
				id: "browser-cleanup",
				message: "Could not remove a temporary browser profile.",
				title: "Browser cleanup needed",
				tone: "warning",
			})
		} else if ((next.cleanup ?? []).length === 0) {
			this.#cleanupNotified = false
			this.#notifications?.dismiss("browser-cleanup")
		}
	}

	async startLogin(): Promise<boolean> {
		this.loading = true
		this.error = ""
		try {
			await accountBackend.StartLoginBrowser()
			await this.refresh()
			return true
		} catch (error) {
			this.setError(
				"Browser not opened",
				errorMessage(error, browserOperationError),
			)
			return false
		} finally {
			this.loading = false
		}
	}

	async openAccount(accountId: number, pageUrl: string): Promise<void> {
		this.error = ""
		try {
			await accountBackend.OpenAccountBrowser(accountId, pageUrl)
			await this.refresh()
		} catch (error) {
			this.#notifications?.show({
				id: `browser-account-${accountId}`,
				message: errorMessage(error, browserOperationError),
				title: "Browser not opened",
				tone: "error",
			})
		}
	}

	accountSessionId(accountId: number): string {
		return (
			(this.snapshot.sessions ?? []).find(
				(session) =>
					session.mode === Mode.ModeSaved &&
					session.accountId === accountId &&
					session.lifecycle !== Lifecycle.LifecycleFailed,
			)?.id ?? ""
		)
	}

	async focus(id: string): Promise<void> {
		try {
			await accountBackend.FocusBrowserSession(id)
		} catch (error) {
			this.#notifications?.show({
				id: `browser-focus-${id}`,
				message: errorMessage(error, browserOperationError),
				title: "Browser not focused",
				tone: "error",
			})
		}
	}

	async close(id: string): Promise<void> {
		await this.#attempt("Browser not closed", () =>
			accountBackend.CloseBrowserSession(id),
		)
	}

	async closeAllLogin(): Promise<boolean> {
		return this.#attempt("Browsers not closed", () =>
			accountBackend.CloseAllLoginBrowsers(),
		)
	}

	async save(selected: string[]): Promise<SaveResult | null> {
		this.loading = true
		this.error = ""
		try {
			const saveResult = await accountBackend.SaveBrowserCandidates(selected)
			await this.refresh()
			return saveResult
		} catch (error) {
			this.setError(
				"Accounts not saved",
				errorMessage(error, browserOperationError),
			)
			return null
		} finally {
			this.loading = false
		}
	}

	async discard(): Promise<void> {
		await this.#attempt("Sign-ins not discarded", () =>
			accountBackend.DiscardBrowserCandidates(),
		)
	}

	async download(redownload = false): Promise<void> {
		this.error = ""
		this.#runtimeDownloadPending = true
		this.#runtimeDownloadReplacing = redownload
		this.#notifications?.dismiss("browser-runtime-download")
		try {
			if (redownload) await accountBackend.RedownloadBrowserRuntime()
			else await accountBackend.DownloadBrowserRuntime()
			await this.refresh()
		} catch (error) {
			this.#runtimeDownloadPending = false
			this.#runtimeDownloadReplacing = false
			this.setError(
				"Browser not downloaded",
				errorMessage(error, browserOperationError),
			)
		}
	}

	async cancelDownload(): Promise<void> {
		this.error = ""
		try {
			await accountBackend.CancelBrowserRuntimeDownload()
		} catch (error) {
			this.setError(
				"Download not canceled",
				errorMessage(error, browserOperationError),
			)
		}
	}

	async removeRuntime(): Promise<void> {
		await this.#attempt("Browser not removed", () =>
			accountBackend.RemoveBrowserRuntime(),
		)
	}

	async effects(): Promise<ShutdownEffects> {
		return accountBackend.GetBrowserShutdownEffects()
	}

	async retryCleanup(): Promise<void> {
		await this.#attempt("Browser cleanup not completed", () =>
			accountBackend.RetryBrowserCleanup(),
		)
	}

	async #attempt(
		failureTitle: string,
		action: () => Promise<unknown>,
	): Promise<boolean> {
		this.error = ""
		try {
			await action()
			await this.refresh()
			return true
		} catch (error) {
			this.setError(failureTitle, errorMessage(error, browserOperationError))
			return false
		}
	}
}

export const browserStore = new BrowserStore()
