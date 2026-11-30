<script lang="ts">
	import type { GamePlace } from "../backend/bridge"
	import ConfirmationDialog from "../shared/ConfirmationDialog.svelte"
	import type { GamesStore } from "./games-store.svelte"

	let {
		store,
		place,
		onClose,
	}: { store: GamesStore; place: GamePlace; onClose: () => void } = $props()

	const hasNickname = $derived(!!store.nicknameFor(place.placeId))

	// Another view can remove the bookmark while the dialog is open, and a
	// toggle would then add it back.
	async function removeBookmark(): Promise<void> {
		if (store.isBookmarked(place.placeId)) await store.toggleBookmark(place)
		onClose()
	}
</script>

<ConfirmationDialog
	title="Remove bookmark"
	description={`${place.name} leaves your bookmarks${hasNickname ? ", with its nickname" : ""}. This cannot be undone.`}
	confirmLabel="Remove bookmark"
	progressLabel="Removing…"
	isWorking={store.savingBookmark}
	onConfirm={() => void removeBookmark()}
	onCancel={onClose} />
