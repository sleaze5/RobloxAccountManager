// A refresh during a load waits for one more load. Only the last load
// clears the shared promise, before it returns control to other callers.
export function coalesce(load: () => Promise<void>): () => Promise<void> {
	let running: Promise<void> | null = null,
		isQueued = false
	const run = async (pending: Promise<void>): Promise<void> => {
		try {
			await pending
		} catch (error) {
			isQueued = false
			running = null
			throw error
		}
		if (isQueued) {
			isQueued = false
			await run(load())
		} else running = null
	}
	return async () => {
		if (running) isQueued = true
		else running = run(load())
		return running
	}
}
