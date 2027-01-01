<script lang="ts">
	import usersThreeIcon from "@phosphor-icons/core/regular/users-three.svg?raw"
	import ProfileImage from "../shared/ProfileImage.svelte"

	type Size = "sm" | "md" | "xl"
	let { url, size = "md" }: { url: string; size?: Size } = $props()

	const sizes: Record<Size, string> = {
		sm: "size-8",
		md: "size-9",
		xl: "size-24",
	}
</script>

<span class={["thumbnail", sizes[size]]} aria-hidden="true">
	<ProfileImage {url} fallbackIcon={usersThreeIcon} />
</span>
