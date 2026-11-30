<script lang="ts">
	import circleNotchIcon from "@phosphor-icons/core/regular/circle-notch.svg?raw"
	import fileMagnifyingGlassIcon from "@phosphor-icons/core/regular/file-magnifying-glass.svg?raw"
	import gameControllerIcon from "@phosphor-icons/core/regular/game-controller.svg?raw"
	import gearIcon from "@phosphor-icons/core/regular/gear.svg?raw"
	import handshakeIcon from "@phosphor-icons/core/regular/handshake.svg?raw"
	import lockKeyIcon from "@phosphor-icons/core/regular/lock-key.svg?raw"
	import storefrontIcon from "@phosphor-icons/core/regular/storefront.svg?raw"
	import usersIcon from "@phosphor-icons/core/regular/users.svg?raw"
	import usersThreeIcon from "@phosphor-icons/core/regular/users-three.svg?raw"
	import Icon from "../shared/Icon.svelte"
	import { moveTabFocus } from "../shared/move-shortcut"
	import type { AccountStore } from "../accounts/account-store.svelte"

	type NavigationPage =
		| "accounts"
		| "social"
		| "groups"
		| "games"
		| "catalog"
		| "logs-explorer"

	let {
		store,
		activePage,
		onPage,
		onSettings,
		onLock,
	}: {
		store: AccountStore
		activePage: NavigationPage
		onPage: (page: NavigationPage) => void
		onSettings: () => void
		onLock: () => void
	} = $props()
	const actionClass =
		"flex w-8 items-center justify-center text-fg-muted transition-colors duration-100 hover:text-fg"
</script>

<div class="tab-bar bg-surface pr-3">
	<nav class="flex items-stretch" aria-label="Page navigation" data-tab-row>
		<button
			class="tab"
			type="button"
			onkeydown={moveTabFocus}
			aria-current={activePage === "accounts" ? "page" : undefined}
			onclick={() => onPage("accounts")}>
			<Icon svg={usersIcon} size={16} aria-hidden="true" />
			<span>Accounts</span>
		</button>
		<button
			class="tab"
			type="button"
			onkeydown={moveTabFocus}
			aria-current={activePage === "social" ? "page" : undefined}
			onclick={() => onPage("social")}>
			<Icon svg={handshakeIcon} size={16} aria-hidden="true" />
			<span>Social</span>
		</button>
		<button
			class="tab"
			type="button"
			onkeydown={moveTabFocus}
			aria-current={activePage === "groups" ? "page" : undefined}
			onclick={() => onPage("groups")}>
			<Icon svg={usersThreeIcon} size={16} aria-hidden="true" />
			<span>Groups</span>
		</button>
		<button
			class="tab"
			type="button"
			onkeydown={moveTabFocus}
			aria-current={activePage === "games" ? "page" : undefined}
			onclick={() => onPage("games")}>
			<Icon svg={gameControllerIcon} size={16} aria-hidden="true" />
			<span>Games</span>
		</button>
		<button
			class="tab"
			type="button"
			onkeydown={moveTabFocus}
			aria-current={activePage === "catalog" ? "page" : undefined}
			onclick={() => onPage("catalog")}>
			<Icon svg={storefrontIcon} size={16} aria-hidden="true" />
			<span>Marketplace</span>
		</button>
		<button
			class="tab"
			type="button"
			onkeydown={moveTabFocus}
			aria-current={activePage === "logs-explorer" ? "page" : undefined}
			onclick={() => onPage("logs-explorer")}>
			<Icon svg={fileMagnifyingGlassIcon} size={16} aria-hidden="true" />
			<span>Logs Explorer</span>
		</button>
	</nav>
	<div class="ml-auto flex">
		<button
			class={actionClass}
			type="button"
			aria-label="Lock vault"
			data-tooltip="Lock vault"
			data-tooltip-side="bottom-end"
			disabled={!store.vault.unlocked || store.busy}
			onclick={onLock}>
			{#if store.busy}<Icon
					svg={circleNotchIcon}
					class="spinner"
					size={16}
					aria-hidden="true" />{:else}<Icon
					svg={lockKeyIcon}
					class="animate-pop"
					size={16}
					aria-hidden="true" />{/if}
		</button>
		<button
			class={actionClass}
			type="button"
			aria-label="Settings"
			data-tooltip="Settings"
			data-tooltip-side="bottom-end"
			onclick={onSettings}>
			<Icon svg={gearIcon} class="animate-pop" size={16} aria-hidden="true" />
		</button>
	</div>
</div>
