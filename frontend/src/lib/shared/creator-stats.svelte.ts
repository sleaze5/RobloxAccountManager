import { accountBackend } from "../backend/bridge"
import type { CreatorStats } from "../backend/bridge"
import type { ProfileStat } from "./ProfileStats.svelte"

const exactNumbers = new Intl.NumberFormat("en-US"),
	compactNumbers = new Intl.NumberFormat("en-US", {
		notation: "compact",
		maximumFractionDigits: 1,
	})

// CreatorStatsLoad holds the sums of the public games of a user or a group,
// which a profile shows beside its other headline numbers.
export class CreatorStatsLoad {
	stats = $state.raw<CreatorStats | null>(null)

	// load reads the sums for the creator, and returns a function that
	// cancels the read.
	load(creatorType: "User" | "Group", creatorId: number): () => void {
		this.stats = null
		if (creatorId <= 0) return () => {}
		let isCurrent = true
		const request = accountBackend.GetCreatorStats(creatorType, creatorId)
		void (async () => {
			try {
				const stats = await request
				if (isCurrent) this.stats = stats
			} catch {
				// The backend logs the failure. The sums are secondary, so the
				// profile shows its other numbers without them.
			}
		})()
		return () => {
			isCurrent = false
			void request.cancel()
		}
	}
}

// creatorProfileStats lists the players and visits of the creator's public
// games, or nothing for a creator without public games.
export function creatorProfileStats(stats: CreatorStats | null): ProfileStat[] {
	if (!stats?.gameCount) return []
	const games = `${exactNumbers.format(stats.gameCount)}${stats.hasMoreGames ? "+" : ""} public ${stats.gameCount === 1 ? "game" : "games"}`
	return [
		{
			id: "creator-playing",
			value: compactNumbers.format(stats.playing),
			label: "playing",
			description: `${exactNumbers.format(stats.playing)} ${stats.playing === 1 ? "player" : "players"} in ${games} now`,
			isLive: stats.playing > 0,
		},
		{
			id: "creator-visits",
			value: compactNumbers.format(stats.visits),
			label: stats.visits === 1 ? "visit" : "visits",
			description: `${exactNumbers.format(stats.visits)} ${stats.visits === 1 ? "visit" : "visits"} across ${games}`,
		},
	]
}
