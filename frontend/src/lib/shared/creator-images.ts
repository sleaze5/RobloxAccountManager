import { accountBackend } from "../backend/bridge"

export type CreatorKind = "User" | "Group"

const imageRequestsByCreatorKey = new Map<string, Promise<string>>()

// loadCreatorImage reads the avatar headshot of a user or the icon of a
// group once, and shares it between every card that shows the creator. A
// failed read resolves to an empty image, and the next card reads it again.
export function loadCreatorImage(
	kind: CreatorKind,
	creatorId: number,
): Promise<string> {
	const key = `${kind}:${creatorId}`,
		cachedRequest = imageRequestsByCreatorKey.get(key)
	if (cachedRequest) return cachedRequest
	const request = readCreatorImage(kind, creatorId).then((imageUrl) => {
		// Roblox omits an image while it renders it.
		if (!imageUrl) imageRequestsByCreatorKey.delete(key)
		return imageUrl
	})
	imageRequestsByCreatorKey.set(key, request)
	return request
}

async function readCreatorImage(kind: CreatorKind, creatorId: number): Promise<string> {
	try {
		const images =
			kind === "Group"
				? await accountBackend.GetGroupIcons([creatorId])
				: await accountBackend.GetAvatarHeadshots([creatorId])
		return images?.[0]?.imageUrl ?? ""
	} catch {
		// The card shows the creator without an image, and the backend logs
		// the failure.
		return ""
	}
}
