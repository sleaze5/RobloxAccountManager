import { AccountProfileSection, accountBackend } from "../backend/bridge"
import type { CancelableRequest } from "../shared/cancelable-request"

export async function readRobuxBalance(
	accountId: number,
	track: <T>(request: CancelableRequest<T>) => Promise<T>,
): Promise<number | null> {
	try {
		const profile = await track(
			accountBackend.GetAccountProfile(
				accountId,
				AccountProfileSection.ProfileSectionRobux,
			),
		)
		return profile.robux
	} catch {
		// The backend logs the failure.
		return null
	}
}
