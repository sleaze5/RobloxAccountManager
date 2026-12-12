// A refresh during a load waits for one more load. Only the last load
// clears the shared promise, before it returns control to other callers.
export function coalesce(load: () => Promise<void>): () => Promise<void> {
	let running: Promise<void> | null = null,
		isQueued = false
	const run = async (pending: Promise<void>): Promise<void> => {
		try {
			await pending
			if (isQueued) {
				isQueued = false
				return run(load())
			}
		} catch (error) {
			isQueued = false
			running = null
			throw error
		}
		running = null
	}
	return async () => {
		if (running) isQueued = true
		else running = run(load())
		return running
	}
}
