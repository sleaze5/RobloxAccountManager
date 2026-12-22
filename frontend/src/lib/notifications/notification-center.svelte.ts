import { createContext, untrack } from "svelte"

export interface NotificationAction {
	label: string
	emphasis?: boolean
	onClick: () => void | Promise<void>
}

type NotificationTone = "info" | "success" | "warning" | "error"

interface NotificationInput {
	id?: string
	tone?: NotificationTone
	title: string
	message: string
	actions?: NotificationAction[]
	dismissible?: boolean
	durationMs?: number
}

export interface AppNotification {
	id: string
	tone: NotificationTone
	title: string
	message: string
	actions: NotificationAction[]
	dismissible: boolean
}

export class NotificationCenter {
	items = $state<AppNotification[]>([])
	#nextId = 0
	readonly #timers = new Map<string, number>()
	readonly #durations = new Map<string, number>()

	show(input: NotificationInput): string {
		const id = input.id ?? `notification-${++this.#nextId}`,
			// An error takes longer to read and act on than a result.
			durationMs = input.durationMs ?? (input.tone === "error" ? 8000 : 5000),
			notification: AppNotification = {
				actions: input.actions ?? [],
				dismissible: input.dismissible ?? true,
				id,
				message: input.message,
				title: input.title,
				tone: input.tone ?? "info",
			}
		// An effect that shows or dismisses a notification must not run again when
		// the list changes, or it would show a dismissed notification again.
		const others = untrack(() => this.items).filter((shown) => shown.id !== id)
		this.items = [...others, notification]
		this.#clearTimer(id)
		this.#durations.delete(id)
		if (notification.actions.length === 0 && durationMs > 0) {
			this.#durations.set(id, durationMs)
			this.resume(id)
		}
		return id
	}

	pause(id: string): void {
		this.#clearTimer(id)
	}

	resume(id: string): void {
		const durationMs = this.#durations.get(id)
		if (durationMs === undefined || this.#timers.has(id)) return
		this.#timers.set(
			id,
			window.setTimeout(() => this.dismiss(id), durationMs),
		)
	}

	#clearTimer(id: string): void {
		window.clearTimeout(this.#timers.get(id))
		this.#timers.delete(id)
	}

	dismiss(id: string): void {
		this.#clearTimer(id)
		this.#durations.delete(id)
		const items = untrack(() => this.items)
		if (!items.some((shown) => shown.id === id)) {
			return
		}
		this.items = items.filter((shown) => shown.id !== id)
	}

	dispose(): void {
		for (const timer of this.#timers.values()) window.clearTimeout(timer)
		this.#timers.clear()
		this.#durations.clear()
		this.items = []
	}
}

export const [getNotificationCenter, setNotificationCenter] =
	createContext<NotificationCenter>()
