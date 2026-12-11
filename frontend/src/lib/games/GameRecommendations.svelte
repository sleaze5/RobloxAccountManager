<script lang="ts">
	import gameControllerIcon from "@phosphor-icons/core/regular/game-controller.svg?raw"
	import { AccountScope } from "../accounts/account-scope"
	import type { AccountStore } from "../accounts/account-store.svelte"
	import { accountBackend } from "../backend/bridge"
	import type { RecommendedGame } from "../backend/bridge"
	import ItemTile from "../shared/ItemTile.svelte"
	import { getProfilePreviews } from "../shared/profile-preview"
	import TileCarousel from "../shared/TileCarousel.svelte"

	// GameRecommendations shows the games that Roblox recommends to the
	// players of a game, as it recommends them to the selected account. A game
	// without recommendations shows nothing.
	let {
		accounts,
		universeId,
		refreshCount,
	}: {
		accounts: AccountStore
		universeId: number
		// refreshCount changes when the game details refresh, which reads the
		// recommendations again.
		refreshCount: number
	} = $props()

	const previews = getProfilePreviews(),
		headingId = $props.id(),
		compactNumbers = new Intl.NumberFormat(undefined, {
			notation: "compact",
			maximumFractionDigits: 1,
		}),
		percent = new Intl.NumberFormat(undefined, {
			style: "percent",
			maximumFractionDigits: 0,
		}),
		selectedAccountId = $derived(accounts.selectedAccount.id)
	let recommendations = $state.raw<RecommendedGame[]>([])

	$effect(() => {
		const scope = new AccountScope(selectedAccountId, accounts),
			requestedUniverseId = universeId
		void refreshCount
		recommendations = []
		if (requestedUniverseId <= 0 || !scope.isCurrent || scope.accountId <= 0) return
		void (async () => {
			try {
				const listedGames = await scope.track(
					accountBackend.ListRecommendedGames(
						scope.accountId,
						requestedUniverseId,
					),
				)
				if (scope.isCurrent) recommendations = listedGames ?? []
			} catch {
				// The backend logs the failure. The recommendations are
				// secondary, so the profile shows the game without them.
			}
		})()
		return () => scope.dispose()
	})

	// gameCounts shows the counts that Roblox shows on a game tile.
	function gameCounts(game: RecommendedGame): string {
		const votes = game.upVotes + game.downVotes,
			rating = votes > 0 ? `${percent.format(game.upVotes / votes)} liked` : ""
		return [rating, `${compactNumbers.format(game.playing)} playing`]
			.filter(Boolean)
			.join(" · ")
	}
</script>

{#if recommendations.length > 0}
	<div class="min-w-0 animate-enter">
		<TileCarousel id={headingId} label="People also join">
			{#snippet heading()}
				People also join
			{/snippet}
			{#each recommendations as game (game.place.universeId)}
				<li class="w-36 shrink-0">
					<ItemTile
						name={game.place.name}
						imageUrl={game.place.iconUrl}
						fallbackIcon={gameControllerIcon}
						detail={gameCounts(game)}
						actionLabel="Show game"
						onOpen={() =>
							previews.show({
								kind: "Place",
								placeId: game.place.placeId,
							})} />
				</li>
			{/each}
		</TileCarousel>
	</div>
{/if}
