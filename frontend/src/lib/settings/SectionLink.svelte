<script lang="ts">
	import copyIcon from "@phosphor-icons/core/regular/copy.svg?raw"
	import { getNotificationCenter } from "../notifications/notification-center.svelte"
	import { copyValue } from "../shared/clipboard"
	import Icon from "../shared/Icon.svelte"

	// SectionLink copies the link of the website that a settings section is
	// about. The app never opens the system browser.
	let { label, url }: { label: string; url: string } = $props()

	const notifications = getNotificationCenter()
</script>

<button
	class="-my-0.5 button-ghost-sm"
	type="button"
	aria-label={`Copy ${label} link`}
	data-tooltip={`Copy ${label} link`}
	data-tooltip-side="bottom-end"
	onclick={() => void copyValue(notifications, url, `${label} link`)}>
	<Icon svg={copyIcon} size={14} aria-hidden="true" />
</button>
