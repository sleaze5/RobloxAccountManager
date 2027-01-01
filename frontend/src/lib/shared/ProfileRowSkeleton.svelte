<script lang="ts">
	import Skeleton from "./Skeleton.svelte"

	let { label }: { label: string } = $props()
</script>

<div class="flex min-w-0 items-center gap-2 py-1.5">
	<span class="size-9 shrink-0 skeleton rounded-sm"></span>
	<span class="flex min-w-0 flex-1 flex-col leading-snug">
		<span class="text-sm"><Skeleton className="w-28" {label} /></span>
		<span class="text-2xs"><Skeleton className="w-20" label="" /></span>
	</span>
</div>
