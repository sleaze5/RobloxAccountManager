<script lang="ts">
	import type { GamePlaceSummary } from "../backend/bridge"
	import { getProfilePreviews } from "../shared/profile-preview"
	import ProfileCard from "../shared/ProfileCard.svelte"
	import ProfileCardSkeleton from "../shared/ProfileCardSkeleton.svelte"
	import { loadGamePlace } from "./game-place-cache"
	import { creatorByline, getGamesStore } from "./games-store.svelte"

	// GameCard loads a place and shows it as a card that opens its preview.
	// It shows nothing when the place does not load.
	let { universeId, placeId }: { universeId: number; placeId: number } = $props()
	const games = getGamesStore(),
		previews = getProfilePreviews()

	let summary = $state<GamePlaceSummary | null>(null),
		isLoading = $state(true)

	$effect(() => {
		const request = loadGamePlace(universeId, placeId)
		summary = null
		isLoading = true
		let isCurrent = true
		void request.then((loadedSummary) => {
			if (!isCurrent) return loadedSummary
			summary = loadedSummary
			isLoading = false
			return loadedSummary
		})
		return () => {
			isCurrent = false
		}
	})
</script>

{#if summary?.place}
	{const place = $derived(summary.place)}
	{const rootPlace = $derived(summary.rootPlace)}
	<ProfileCard
		kind="Game"
		imageUrl={place.iconUrl}
		cornerImageUrl={rootPlace?.iconUrl ?? ""}
		title={games.displayName(place)}
		context={rootPlace ? `Subplace of ${games.displayName(rootPlace)}` : ""}
		subtitle={creatorByline(place)}
		hasVerifiedCreator={place.creatorVerified}
		isBookmarked={games.isBookmarked(place.placeId)}
		action={{
			label: "Show game",
			open: () => previews.show({ kind: "Place", placeId: place.placeId }),
		}} />
{:else if isLoading}
	<ProfileCardSkeleton label="Loading game…" />
{/if}
