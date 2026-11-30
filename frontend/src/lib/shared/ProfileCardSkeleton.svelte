<script lang="ts">
	import Skeleton from "./Skeleton.svelte"

	let { label }: { label: string } = $props()
</script>

<div class="flex min-w-0 items-center gap-2 rounded-lg border border-line p-2">
	<span class="size-8 shrink-0 skeleton rounded-md"></span>
	<span class="flex min-w-0 flex-1 flex-col leading-snug">
		<span class="text-xs"><Skeleton className="w-28" {label} /></span>
		<span class="text-2xs"><Skeleton className="w-20" label="" /></span>
	</span>
</div>
