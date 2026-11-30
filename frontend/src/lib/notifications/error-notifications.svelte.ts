import { errorMessage } from "../shared/errors"
import {
	getNotificationCenter,
	type NotificationCenter,
} from "./notification-center.svelte"

// notifyErrors shows each message that readMessage returns as an error
// snackbar while the calling component is mounted. The message is the
// notification ID, so a repeated failure, or one that two components report,
// shows one snackbar. A message that clears, because the action runs again or
// the user fixes the input, takes its snackbar away, so that an old failure
// never shows next to the result that replaced it.
// For a store that runs several kinds of action, title is a function that
// reads the title of the action that failed.
export function notifyErrors(
	title: string | (() => string),
	readMessage: () => string,
): void {
	const notifications = getNotificationCenter()
	let shownId = ""
	$effect(() => {
		const message = readMessage(),
			id = message ? `error:${message}` : ""
		if (shownId && shownId !== id) notifications.dismiss(shownId)
		shownId = id
		if (!message) return
		notifications.show({
			id,
			message,
			title: typeof title === "function" ? title() : title,
			tone: "error",
		})
	})
}

// notifyLoadFailure reports a read that the app needs and cannot repeat on its
// own, such as the build details at startup.
export function notifyLoadFailure(
	notifications: NotificationCenter,
	id: string,
	title: string,
	error: unknown,
): void {
	notifications.show({
		id,
		title,
		tone: "error",
		message: errorMessage(error, "Restart the app and try again."),
	})
}
