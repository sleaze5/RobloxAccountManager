import type { GameEvent } from "../backend/bridge"
import { relativeTime } from "../shared/timestamp"

// eventTiming says whether the event is live, upcoming, or ended, and when
// that changes, as of nowMs.
export function eventTiming(event: GameEvent, nowMs: number): string {
	if (event.endsAtMs <= nowMs) return `Ended ${relativeTime(event.endsAtMs, nowMs)}`
	if (event.startsAtMs <= nowMs)
		return `Live · Ends ${relativeTime(event.endsAtMs, nowMs)}`
	return `Starts ${relativeTime(event.startsAtMs, nowMs)}`
}
