<script lang="ts">
	import copyIcon from "@phosphor-icons/core/regular/copy.svg?raw"
	import globeHemisphereWestIcon from "@phosphor-icons/core/regular/globe-hemisphere-west.svg?raw"
	import { getNotificationCenter } from "../notifications/notification-center.svelte"
	import { copyValue } from "./clipboard"
	import Icon from "./Icon.svelte"
	import {
		getRobloxPageOpener,
		isRobloxPageUrl,
		openInBrowserUnavailableReason,
	} from "./roblox-pages"

	// LinkButton offers a link that a page shows, such as a social link. A
	// Roblox page opens in the browser of the selected account. Any other link
	// copies, because the app never opens the system browser.
	let { label, url }: { label: string; url: string } = $props()

	const robloxPages = getRobloxPageOpener(),
		notifications = getNotificationCenter(),
		opensInBrowser = $derived(isRobloxPageUrl(url))
</script>

<button
	class="button"
	type="button"
	aria-label={opensInBrowser
		? `Open ${label} in browser (${url})`
		: `Copy ${label} link (${url})`}
	data-tooltip={opensInBrowser
		? robloxPages.canOpen
			? url
			: openInBrowserUnavailableReason
		: `Copy ${url}`}
	disabled={opensInBrowser && !robloxPages.canOpen}
	onclick={() => {
		if (opensInBrowser) robloxPages.open(url)
		else void copyValue(notifications, url, `${label} link`)
	}}>
	<Icon
		svg={opensInBrowser ? globeHemisphereWestIcon : copyIcon}
		size={14}
		aria-hidden="true" />
	{label}
</button>
