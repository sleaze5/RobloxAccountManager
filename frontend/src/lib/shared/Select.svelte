<script lang="ts" generics="T extends string | number">
	import { fromAction } from "svelte/attachments"
	import caretDownIcon from "@phosphor-icons/core/regular/caret-down.svg?raw"
	import caretUpIcon from "@phosphor-icons/core/regular/caret-up.svg?raw"
	import checkIcon from "@phosphor-icons/core/regular/check.svg?raw"
	import Icon from "./Icon.svelte"
	import ProfileImage from "./ProfileImage.svelte"
	import { tick } from "svelte"
	import { focusMenuItemForKey, liftToTopLayer, menuIn, menuOut } from "./transitions"

	let {
		label,
		value,
		options,
		disabled = false,
		className = "w-36",
		variant = "field",
		onChange,
	}: {
		label: string
		value: T
		options: {
			value: T
			label: string
			description?: string
			group?: string
			image?: string
		}[]
		disabled?: boolean
		className?: string
		variant?: "field" | "status-strip"
		onChange: (value: T) => void
	} = $props()
	let open = $state(false),
		root = $state<HTMLDivElement>(),
		menu = $state<HTMLDivElement>(),
		trigger = $state<HTMLButtonElement>()
	const maxMenuHeight = 280
	let menuPosition = $state("")
	const menuID = $props.id()
	const selected = $derived(options.find((option) => option.value === value)),
		selectedLabel = $derived(selected?.label ?? "")

	$effect(() => {
		if (disabled) open = false
	})

	async function show(): Promise<void> {
		const bounds = trigger?.getBoundingClientRect()
		if (!bounds) return
		const width = Math.min(
			Math.max(
				bounds.width,
				options.some(
					(option) => option.description && option.image === undefined,
				)
					? 320
					: 0,
				variant === "status-strip" ? 256 : 0,
			),
			window.innerWidth - 24,
		)
		menuPosition = `position: fixed; visibility: hidden; width: ${width}px;`
		open = true
		await tick()
		if (!open || !menu) return
		const below = window.innerHeight - bounds.bottom - 12,
			above = bounds.top - 12,
			height = Math.min(menu.getBoundingClientRect().height, maxMenuHeight),
			opensUp = below < Math.min(height, above),
			left = Math.max(12, Math.min(bounds.left, window.innerWidth - width - 12)),
			edge = opensUp
				? `bottom: ${window.innerHeight - bounds.top + 4}px; top: auto;`
				: `top: ${bounds.bottom + 4}px;`
		menuPosition = `position: fixed; ${edge} left: ${left}px; right: auto; width: ${width}px; --select-menu-height: ${Math.max(28, Math.min(maxMenuHeight, opensUp ? above : below))}px; --menu-origin: ${opensUp ? "bottom" : "top"} left;`
		await tick()
		root?.querySelector<HTMLButtonElement>("[aria-selected='true']")?.focus()
	}

	function close(restoreFocus = false): void {
		open = false
		if (restoreFocus) trigger?.focus()
	}

	function handleKeydown(event: KeyboardEvent): void {
		if (event.key === "Escape") {
			event.preventDefault()
			event.stopPropagation()
			close(true)
			return
		}
		if (event.key === "Tab") {
			close(true)
			return
		}
		focusMenuItemForKey(
			event,
			Array.from(
				root?.querySelectorAll<HTMLButtonElement>("[role='option']") ?? [],
			),
		)
	}
</script>

<svelte:window
	onresize={() => close()}
	onscrollcapture={(event) => {
		if (open && event.target instanceof Node && !root?.contains(event.target))
			close()
	}}
	onclick={(event) => {
		if (open && event.target instanceof Node && !root?.contains(event.target))
			close()
	}} />

<div class={["relative", className]} bind:this={root}>
	<button
		class={variant === "status-strip"
			? "group flex h-5 max-w-full items-center gap-1.5 rounded-md px-1.5 text-2xs transition-colors duration-100 hover:bg-hover aria-expanded:bg-hover"
			: [
					"flex w-full items-center justify-between gap-2 rounded-md border border-line bg-transparent px-2 text-xs font-medium text-fg-muted transition-colors duration-100 hover:border-line-strong hover:bg-hover hover:text-fg focus-visible:border-line-focus aria-expanded:border-line-strong aria-expanded:bg-hover aria-expanded:text-fg",
					selected?.image === undefined ? "h-7" : "h-10 pl-1.5",
				]}
		type="button"
		bind:this={trigger}
		aria-label={label}
		aria-haspopup="listbox"
		aria-expanded={open}
		aria-controls={open ? menuID : undefined}
		{disabled}
		onclick={() => {
			if (open) close()
			else void show()
		}}
		onkeydown={(event) => {
			if (event.key === "ArrowDown" || event.key === "ArrowUp") {
				event.preventDefault()
				void show()
			}
		}}>
		{#if variant === "status-strip"}
			{#if selected?.image !== undefined}<span
					class="relative grid size-4 shrink-0 place-items-center overflow-hidden rounded-sm border border-line-strong bg-raised"
					aria-hidden="true"><ProfileImage url={selected.image} /></span
				>{/if}<span
				class="truncate font-medium text-fg-muted group-hover:text-fg group-aria-expanded:text-fg"
				>{selectedLabel}</span
			>{#if selected?.description}<span
					class="truncate text-fg-faint group-hover:text-fg-muted group-aria-expanded:text-fg-muted"
					>{selected.description}</span
				>{/if}<Icon
				svg={caretUpIcon}
				class={[
					"shrink-0 text-fg-faint transition-transform duration-100 group-hover:text-fg-muted group-aria-expanded:text-fg-muted",
					open && "rotate-180",
				]}
				size={12}
				aria-hidden="true" />
		{:else if selected?.image !== undefined}
			<span class="flex min-w-0 items-center gap-2">
				<span
					class="relative grid size-7 shrink-0 place-items-center overflow-hidden rounded-md border border-line-strong bg-raised"
					aria-hidden="true"><ProfileImage url={selected.image} /></span>
				<span class="flex min-w-0 flex-col text-left leading-snug">
					<span class="truncate text-fg">{selectedLabel}</span>
					{#if selected.description}<small
							class="truncate text-2xs font-normal text-fg-muted"
							>{selected.description}</small
						>{/if}
				</span>
			</span>
		{:else}
			<span class="truncate">{selectedLabel}</span>
		{/if}{#if variant === "field"}<Icon
				svg={caretDownIcon}
				class={[
					"shrink-0 transition-transform duration-100",
					open && "rotate-180",
				]}
				size={16}
				aria-hidden="true" />{/if}
	</button>
	{#if open}
		<div
			class="overflow-hidden rounded-xl border border-line-strong bg-overlay shadow-menu"
			bind:this={menu}
			{@attach fromAction(liftToTopLayer)}
			style={menuPosition}
			id={menuID}
			role="listbox"
			tabindex="-1"
			aria-label={label}
			onkeydown={handleKeydown}
			in:menuIn
			out:menuOut>
			<div
				class="max-h-(--select-menu-height) overflow-y-auto overscroll-contain p-1">
				{#each options as option, index (option.value)}
					{#if option.group && option.group !== options[index - 1]?.group}
						<div
							class="px-2 pt-2 pb-1 text-2xs font-semibold text-fg-faint"
							aria-hidden="true">
							{option.group}
						</div>
					{/if}
					<button
						class={[
							"flex w-full items-center justify-between gap-2 rounded-md px-2 text-left text-xs font-medium text-fg-muted transition-colors duration-100 hover:bg-hover hover:text-fg focus-visible:bg-hover focus-visible:text-fg aria-selected:bg-hover aria-selected:text-fg",
							option.description ? "py-2" : "h-7",
						]}
						type="button"
						role="option"
						aria-label={option.group
							? `${option.label}, ${option.group}`
							: option.label}
						aria-describedby={option.description
							? `${menuID}-${index}-description`
							: undefined}
						aria-selected={option.value === value}
						tabindex={option.value === value ? 0 : -1}
						onclick={() => {
							onChange(option.value)
							close(true)
						}}>
						<span class="flex min-w-0 items-center gap-2">
							{#if option.image !== undefined}<span
									class="relative grid size-7 shrink-0 place-items-center overflow-hidden rounded-md border border-line-strong bg-raised"
									aria-hidden="true"
									><ProfileImage url={option.image} /></span
								>{/if}
							<span class="flex min-w-0 flex-col gap-1">
								<span class="truncate">{option.label}</span>
								{#if option.description}<small
										class="text-2xs leading-snug font-normal text-fg-muted"
										id={`${menuID}-${index}-description`}
										>{option.description}</small
									>{/if}
							</span>
						</span>{#if option.value === value}<Icon
								svg={checkIcon}
								class="shrink-0"
								size={16}
								aria-hidden="true" />{/if}
					</button>
				{/each}
			</div>
		</div>
	{/if}
</div>
