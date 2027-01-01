<script lang="ts">
	import type { Snippet } from "svelte"

	// ProfileHeader heads the Overview of an account, a user, a group, or a
	// game with its picture, its name, and the lines below the name. marks are
	// the icons after the name, such as Verified, and nicknameLine is the
	// nickname that follows them.
	let {
		titleId,
		name,
		picture,
		marks,
		nicknameLine,
		children,
	}: {
		titleId: string
		name: string
		picture: Snippet
		marks?: Snippet
		nicknameLine?: Snippet
		children: Snippet
	} = $props()

	const graphemes = new Intl.Segmenter(undefined, { granularity: "grapheme" })
	// The last character stays on the line of the marks, even when a long word
	// wraps.
	const trimmedName = $derived(name.trimEnd()),
		lastCharacterStart = $derived(
			Array.from(graphemes.segment(trimmedName)).at(-1)?.index ?? 0,
		)
</script>

<div class="flex items-start gap-3">
	{@render picture()}
	<div class="flex min-w-0 flex-1 flex-col gap-1">
		<div class="min-w-0 leading-6">
			<h2
				id={titleId}
				class="mr-1 inline text-lg font-semibold tracking-tight wrap-anywhere text-fg select-text">
				{trimmedName.slice(0, lastCharacterStart)}<span
					class="whitespace-nowrap"
					>{trimmedName.slice(lastCharacterStart)}{@render marks?.()}</span>
			</h2>
			{@render nicknameLine?.()}
		</div>
		{@render children()}
	</div>
</div>
