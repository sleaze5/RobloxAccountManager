<script lang="ts">
	let {
		id,
		label,
		count,
	}: {
		id: string
		label: string
		count: number
	} = $props()
</script>

<h3 {id} class="section-heading">
	{label}
	<span class="heading-count">{count}</span>
</h3>
