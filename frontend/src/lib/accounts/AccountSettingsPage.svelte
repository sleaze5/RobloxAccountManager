<script lang="ts">
	import { notifyErrors } from "../notifications/error-notifications.svelte"
	import { matchesSearch, searchTerms } from "../shared/search"
	import devicesIcon from "@phosphor-icons/core/regular/devices.svg?raw"
	import hardDrivesIcon from "@phosphor-icons/core/regular/hard-drives.svg?raw"
	import lockKeyIcon from "@phosphor-icons/core/regular/lock-key.svg?raw"
	import magnifyingGlassIcon from "@phosphor-icons/core/regular/magnifying-glass.svg?raw"
	import gavelIcon from "@phosphor-icons/core/regular/gavel.svg?raw"
	import userCircleIcon from "@phosphor-icons/core/regular/user-circle.svg?raw"
	import xIcon from "@phosphor-icons/core/regular/x.svg?raw"
	import Icon from "../shared/Icon.svelte"
	import NoMatchingSettings from "../shared/NoMatchingSettings.svelte"
	import ProfilePageHeader from "../shared/ProfilePageHeader.svelte"
	import RefreshIcon from "../shared/RefreshIcon.svelte"
	import { onMount, tick, untrack } from "svelte"
	import SidebarResizer from "../layout/SidebarResizer.svelte"
	import { accountSubpageSidebarMinimumWidth } from "../layout/sidebar-widths"
	import type { WorkspaceState } from "../layout/workspace-state.svelte"
	import { AccountSettingKey as Key } from "../backend/bridge"
	import type { AccountSettingOption, AccountSettingView } from "../backend/bridge"
	import AccountEditDialog from "../dialogs/AccountEditDialog.svelte"
	import SavedPasswordDialog from "../dialogs/SavedPasswordDialog.svelte"
	import SignOutSessionsDialog from "../dialogs/SignOutSessionsDialog.svelte"
	import type { AccountEditKind } from "../dialogs/AccountEditDialog.svelte"
	import type { NotificationCenter } from "../notifications/notification-center.svelte"
	import PrivateServerDialog from "../private-servers/PrivateServerDialog.svelte"
	import type { OwnedPrivateServer } from "../backend/bridge"
	import type { AccountStore } from "./account-store.svelte"
	import AccountDetailsPanel, {
		accountDetailsFields,
	} from "./AccountDetailsPanel.svelte"
	import AccountSessionsList from "./AccountSessionsList.svelte"
	import AccountStandingPanel from "./AccountStandingPanel.svelte"
	import { AccountStandingState } from "./account-standing-state.svelte"
	import RobuxHistoryList from "./RobuxHistoryList.svelte"
	import { RobuxHistoryState } from "./robux-history-state.svelte"
	import coinsIcon from "@phosphor-icons/core/regular/coins.svg?raw"
	import { AccountSessionsState } from "./account-sessions-state.svelte"
	import type { AccountDetailsFieldId } from "./AccountDetailsPanel.svelte"
	import { AccountDetailsState } from "./account-details-state.svelte"
	import AccountSettingRow from "./AccountSettingRow.svelte"
	import type { SettingRadioOption } from "../shared/SettingRow.svelte"
	import { AccountSettingsState } from "./account-settings-state.svelte"
	import type { AccountSettingValue } from "./account-settings-state.svelte"
	import BlockedUsersList from "./BlockedUsersList.svelte"
	import { BlockedUsersState } from "./blocked-users-state.svelte"
	import OwnedPrivateServersList from "./OwnedPrivateServersList.svelte"
	import { OwnedPrivateServersState } from "./owned-private-servers-state.svelte"

	interface SettingField {
		key: Key
		label: string
		description: string
		type: "toggle" | "radio" | "duration" | "time-window"
	}

	interface SettingSection {
		id: string
		title: string
		fields: SettingField[]
	}

	interface SettingCategory {
		id: string
		label: string
		search: string
		sections: SettingSection[]
	}

	const privacyPlaceholders: SettingRadioOption[] = [
			{ label: "Everyone", value: "AllUsers" },
			{
				label: "Friends, followers, and following",
				value: "FriendsFollowingAndFollowers",
			},
			{ label: "Friends and following", value: "FriendsAndFollowing" },
			{ label: "Friends", value: "Friends" },
			{ label: "No one", value: "NoOne" },
		],
		visibilityPlaceholders: SettingRadioOption[] = [
			...privacyPlaceholders.slice(0, -1),
			{ label: "Trusted friends", value: "TrustedFriends" },
			privacyPlaceholders[privacyPlaceholders.length - 1],
		],
		friendsPlaceholders: SettingRadioOption[] = [
			{ label: "All friends", value: "AllConnections" },
			{ label: "Trusted friends", value: "TrustedConnectionsOnly" },
			{ label: "No one", value: "NoOne" },
		]

	function radioPlaceholders(key: Key): SettingRadioOption[] {
		switch (key) {
			case Key.SettingContentMaturity:
				return [
					{ label: "Minimal", value: "AllAges" },
					{ label: "Mild", value: "NinePlus" },
					{ label: "Moderate", value: "ThirteenPlus" },
					{ label: "Restricted", value: "SeventeenPlus" },
				]
			case Key.SettingPartyChat:
			case Key.SettingPartyVoice:
				return friendsPlaceholders
			case Key.SettingOnlineStatus:
			case Key.SettingFriendsVisibility:
			case Key.SettingPreviousUsernamesVisibility:
			case Key.SettingDescriptionVisibility:
				return visibilityPlaceholders
			case Key.SettingGameJoins:
				return visibilityPlaceholders.map((option) => ({
					label: option.label,
					value:
						(
							{
								AllUsers: "All",
								FriendsFollowingAndFollowers: "Followers",
								FriendsAndFollowing: "Following",
							} as Record<string, string>
						)[option.value] ?? option.value,
				}))
			case Key.SettingAgeRating:
				return [
					{ label: "Everyone", value: "ESRB_AGE_E" },
					{ label: "Everyone 10+", value: "ESRB_AGE_E10" },
					{ label: "Teen", value: "ESRB_AGE_T" },
					{ label: "Mature 17+", value: "ESRB_AGE_M" },
					{ label: "Adults only 18+", value: "ESRB_AGE_AO" },
				]
			case Key.SettingPreviewGames:
				return [
					{ label: "All age groups", value: "AllAgeGroups" },
					{
						label: "Similar age groups and trusted friends",
						value: "SimilarAgeGroupsAndTrustedFriends",
					},
					{ label: "Trusted friends", value: "TrustedFriends" },
					{ label: "No one", value: "NoOne" },
				]
			case Key.SettingStudioCollaboration:
				return [
					{ label: "All age groups", value: "OlderAgeGroupsAllowed" },
					{ label: "Similar age groups", value: "SimilarAgeGroupsOnly" },
					{
						label: "Similar age groups or trusted friends",
						value: "SimilarOrTrustedConnections",
					},
					{ label: "No one", value: "NoOne" },
				]
			case Key.SettingWebsiteTheme:
				return [
					{ label: "Light", value: "Light" },
					{ label: "Dark", value: "Dark" },
				]
			case Key.SettingTradeQuality:
				return ["None", "Low", "Medium", "High"].map((value) => ({
					label: value,
					value,
				}))
			default:
				return privacyPlaceholders
		}
	}

	const categories: SettingCategory[] = [
		{
			id: "content-maturity",
			label: "Content maturity",
			search: "content maturity rating age rating regional iarc esrb acb restrictions parental controls mature minimal mild moderate restricted sensitive issues themes preview games playtests early access",
			sections: [
				{
					id: "maturity-section",
					title: "Content maturity",
					fields: [
						{
							key: Key.SettingContentMaturity,
							label: "Content maturity",
							description:
								"Select the content maturity level allowed on this account.",
							type: "radio",
						},
						{
							key: Key.SettingSensitiveIssues,
							label: "Sensitive issues",
							description:
								"Allow games with sensitive themes and topics.",
							type: "toggle",
						},
						{
							key: Key.SettingAgeRating,
							label: "Age rating",
							description:
								"Select the age rating of the games allowed on this account, in regions where Roblox uses age ratings.",
							type: "radio",
						},
						{
							key: Key.SettingPreviewGames,
							label: "Preview games",
							description:
								"Who can invite you to test their games before Roblox rates or publishes them.",
							type: "radio",
						},
					],
				},
			],
		},
		{
			id: "communication",
			label: "Communication",
			search: "communication chat messages messaging game chat direct chat rephrasing rephrase filter filtered words hashtags ai party voice microphone mic data product improvements camera face tracking input gameplay coordination quick words quick chat outside games roblox chat group chats studio live collaboration age groups",
			sections: [
				{
					id: "game-chat-section",
					title: "Game chat",
					fields: [
						{
							key: Key.SettingGameChat,
							label: "Game chat",
							description: "Allow text chat in games.",
							type: "toggle",
						},
						{
							key: Key.SettingDirectGameChat,
							label: "Direct chat",
							description:
								"Allow direct messages with other players in games.",
							type: "toggle",
						},
						{
							key: Key.SettingChatRephrasing,
							label: "Chat rephrasing",
							description:
								"Let Roblox rewrite filtered words in game chat instead of hiding them.",
							type: "toggle",
						},
					],
				},
				{
					id: "party-friends-section",
					title: "Chat and party with friends",
					fields: [
						{
							key: Key.SettingParty,
							label: "Chat and party with friends",
							description:
								"Join parties and connect with friends across Roblox.",
							type: "toggle",
						},
						{
							key: Key.SettingPartyChat,
							label: "Friends chat",
							description: "Select who can chat with you in parties.",
							type: "radio",
						},
						{
							key: Key.SettingPartyVoice,
							label: "Voice chat with friends",
							description: "Select who can speak with you in parties.",
							type: "radio",
						},
						{
							key: Key.SettingVoiceOptIn,
							label: "Voice chat",
							description: "Allow spatial voice chat in supported games.",
							type: "toggle",
						},
					],
				},
				{
					id: "voice-data-section",
					title: "Voice data usage",
					fields: [
						{
							key: Key.SettingVoiceDataUsage,
							label: "Voice data for product improvements",
							description:
								"Let Roblox use voice recordings to improve its products and services.",
							type: "toggle",
						},
					],
				},
				{
					id: "camera-input-section",
					title: "Camera input",
					fields: [
						{
							key: Key.SettingCamera,
							label: "Camera input",
							description:
								"Use camera tracking to animate your avatar's facial expressions.",
							type: "toggle",
						},
					],
				},
				{
					id: "gameplay-coordination-section",
					title: "Gameplay coordination",
					fields: [
						{
							key: Key.SettingQuickWords,
							label: "Quick words",
							description: "Use preset phrases for quick chat in games.",
							type: "toggle",
						},
					],
				},
				{
					id: "roblox-chat-section",
					title: "Chat outside games",
					fields: [
						{
							key: Key.SettingDirectChat,
							label: "Direct chat",
							description:
								"Who can chat with you directly outside games.",
							type: "radio",
						},
						{
							key: Key.SettingGroupChat,
							label: "Group chats",
							description: "Who can chat with you in group chats.",
							type: "radio",
						},
					],
				},
				{
					id: "studio-section",
					title: "Roblox Studio",
					fields: [
						{
							key: Key.SettingStudioCollaboration,
							label: "Live collaboration",
							description: "Who you can work with live in Studio.",
							type: "radio",
						},
					],
				},
			],
		},
		{
			id: "visibility-private-servers",
			label: "Visibility and private servers",
			search: "visibility privacy online status offline appear offline current game join me follow activity updates social links profile friend list friends list previous usernames past usernames description bio about creators developers third party access who can add private servers invites joins friend suggestions recommendations contacts phone number discovery",
			sections: [
				{
					id: "visibility-section",
					title: "Visibility",
					fields: [
						{
							key: Key.SettingOnlineStatus,
							label: "Online status",
							description: "Select who can see when you are online.",
							type: "radio",
						},
						{
							key: Key.SettingGameJoins,
							label: "Show current game",
							description:
								"Select who can see the game you are playing and join you.",
							type: "radio",
						},
						{
							key: Key.SettingActivityUpdates,
							label: "Share activity updates",
							description:
								"Notify friends about your in-game activity and milestones.",
							type: "toggle",
						},
						{
							key: Key.SettingSocialNetworks,
							label: "Social links",
							description:
								"Select who can see the social links on your profile.",
							type: "radio",
						},
					],
				},
				{
					id: "profile-visibility-section",
					title: "Profile visibility",
					fields: [
						{
							key: Key.SettingFriendsVisibility,
							label: "Friends",
							description:
								"Select who can see your friends on your profile.",
							type: "radio",
						},
						{
							key: Key.SettingPreviousUsernamesVisibility,
							label: "Previous usernames",
							description:
								"Select who can see your previous usernames on your profile.",
							type: "radio",
						},
						{
							key: Key.SettingDescriptionVisibility,
							label: "Description",
							description:
								"Select who can see your description on your profile.",
							type: "radio",
						},
						{
							key: Key.SettingCreatorFriendsAccess,
							label: "Creator access to friends",
							description: "Allow game creators to see your friends.",
							type: "toggle",
						},
					],
				},
				{
					id: "private-servers-section",
					title: "Private servers",
					fields: [
						{
							key: Key.SettingPrivateServerAdditions,
							label: "Who can add me to private servers",
							description:
								"Select who can add you to their private servers.",
							type: "radio",
						},
						{
							key: Key.SettingPrivateServerInvites,
							label: "Who can invite me to private servers",
							description: "Who can invite you to their private servers.",
							type: "radio",
						},
						{
							key: Key.SettingPrivateServerJoins,
							label: "Who can join me in private servers",
							description: "Who can join you in private servers.",
							type: "radio",
						},
					],
				},
				{
					id: "friends-contacts-section",
					title: "Friends and contacts",
					fields: [
						{
							key: Key.SettingFriendSuggestions,
							label: "Friend suggestions",
							description:
								"Receive friend suggestions based on friends in common.",
							type: "toggle",
						},
						{
							key: Key.SettingContactPermission,
							label: "Contact syncing",
							description:
								"Allow Roblox to sync contacts from your devices.",
							type: "toggle",
						},
						{
							key: Key.SettingPhoneDiscovery,
							label: "Phone number discovery",
							description:
								"Let users with your phone number find your account.",
							type: "toggle",
						},
					],
				},
			],
		},
		{
			id: "trading-inventory",
			label: "Trading and inventory",
			search: "trading trades trade requests inventory visibility private inventory trade audience quality filter value",
			sections: [
				{
					id: "inventory-trading-section",
					title: "Trading and inventory",
					fields: [
						{
							key: Key.SettingInventoryVisibility,
							label: "Inventory visibility",
							description: "Select who can view items in your inventory.",
							type: "radio",
						},
						{
							key: Key.SettingTradeAudience,
							label: "Trade audience",
							description: "Select who can send you trade requests.",
							type: "radio",
						},
						{
							key: Key.SettingTradeQuality,
							label: "Trade quality filter",
							description:
								"Filter incoming trade requests by item value.",
							type: "radio",
						},
					],
				},
			],
		},
		{
			id: "notifications",
			label: "Notifications",
			search: "notifications alerts push desktop browser do not disturb dnd quiet hours schedule start end time mute email emails news offers updates announcements marketing",
			sections: [
				{
					id: "notifications-section",
					title: "Notifications",
					fields: [
						{
							key: Key.SettingDesktopNotifications,
							label: "Desktop notifications",
							description:
								"Allow push notifications from Roblox on your computer.",
							type: "toggle",
						},
						{
							key: Key.SettingDoNotDisturb,
							label: "Do not disturb",
							description:
								"Mute notifications on your devices during the Do not disturb hours.",
							type: "toggle",
						},
						{
							key: Key.SettingDoNotDisturbHours,
							label: "Do not disturb hours",
							description:
								"Select the daily hours when Do not disturb mutes notifications.",
							type: "time-window",
						},
						{
							key: Key.SettingNewsEmails,
							label: "News and offers",
							description:
								"Receive emails from Roblox about news, updates, and offers.",
							type: "toggle",
						},
					],
				},
			],
		},
		{
			id: "appearance",
			label: "Appearance",
			search: "appearance theme website light dark mode colors",
			sections: [
				{
					id: "appearance-section",
					title: "Appearance",
					fields: [
						{
							key: Key.SettingWebsiteTheme,
							label: "Website theme",
							description:
								"Select the theme of the Roblox website for this account.",
							type: "radio",
						},
					],
				},
			],
		},
		{
			id: "screen-time-spending",
			label: "Screen time and spending",
			search: "screen time daily limit hours minutes playtime parental controls spending purchases buy robux payments",
			sections: [
				{
					id: "screen-time-section",
					title: "Screen time",
					fields: [
						{
							key: Key.SettingScreenTimeLimit,
							label: "Daily screen time limit",
							description:
								"Limit how long you can use Roblox each day. 24 h means no limit.",
							type: "duration",
						},
					],
				},
				{
					id: "spending-section",
					title: "Spending",
					fields: [
						{
							key: Key.SettingPurchases,
							label: "Purchases",
							description: "Allow purchases on Roblox.",
							type: "toggle",
						},
					],
				},
			],
		},
		{
			id: "security",
			label: "Security",
			search: "security session protection cookie theft device signed in bound auth tokens",
			sections: [
				{
					id: "security-section",
					title: "Security",
					fields: [
						{
							key: Key.SettingSessionProtection,
							label: "Session protection",
							description:
								"Link the cookie to the device that signed in, so that a stolen cookie is harder to use.",
							type: "toggle",
						},
					],
				},
			],
		},
		{
			id: "ads-preferences",
			label: "Ads preferences",
			search: "ads advertising preferences personalized ads tracking data selling sharing partners privacy",
			sections: [
				{
					id: "ads-section",
					title: "Ads preferences",
					fields: [
						{
							key: Key.SettingPersonalizedAdvertising,
							label: "Personalize your ads",
							description:
								"Show ads based on your activity and interests.",
							type: "toggle",
						},
						{
							key: Key.SettingDataSharing,
							label: "Data selling and sharing",
							description:
								"Allow sharing personal data with ad partners.",
							type: "toggle",
						},
					],
				},
			],
		},
	]

	const blockedUsersPage = {
			id: "blocked-users",
			label: "Blocked users",
			search: "blocked users block unblock blocklist ignore",
		},
		privacyLabel = "Privacy, content restrictions, and preferences",
		pages = [
			{
				id: "details",
				label: "Account details",
				icon: userCircleIcon,
				search: "account details info profile",
			},
			{
				id: "standing",
				label: "Account standing",
				icon: gavelIcon,
				search: "account standing status safety dashboard violations warnings bans risk restrictions timeouts suspensions moderation appeals rules",
			},
			{
				id: "privacy",
				label: "Privacy and preferences",
				icon: lockKeyIcon,
				search: "privacy content restrictions parental controls preferences notifications appearance screen time spending security",
			},
			{
				id: "servers",
				label: "Private servers",
				icon: hardDrivesIcon,
				search: "private servers vip servers owned active renew subscription cancel join link invite allowed users",
			},
			{
				id: "sessions",
				label: "Sessions",
				icon: devicesIcon,
				search: "sessions logins signed in devices browsers apps location ip address last active sign out log out logout security",
			},
			{
				id: "robux",
				label: "Robux history",
				icon: coinsIcon,
				search: "robux history transactions purchases sales bought spent earned balance money premium stipends group payouts",
			},
		] as const

	type PageId = (typeof pages)[number]["id"]

	interface PageLoadState {
		isLoading: boolean
		isReady: boolean
		isFresh: boolean
		refresh: () => Promise<void>
	}

	let {
			store,
			workspace,
			notifications,
		}: {
			store: AccountStore
			workspace: WorkspaceState
			notifications: NotificationCenter
		} = $props(),
		restoringScroll = $state(true),
		contentElement = $state<HTMLElement | undefined>(undefined),
		searchInput = $state<HTMLInputElement | undefined>(undefined),
		settingsState = $state<AccountSettingsState | null>(null),
		accountDetailsState = $state<AccountDetailsState | null>(null),
		blockedState = $state<BlockedUsersState | null>(null),
		ownedState = $state<OwnedPrivateServersState | null>(null),
		sessionsState = $state<AccountSessionsState | null>(null),
		robuxState = $state<RobuxHistoryState | null>(null),
		standingState = $state<AccountStandingState | null>(null),
		signOutOpen = $state(false),
		managingServer = $state<OwnedPrivateServer | null>(null),
		editing = $state<AccountEditKind | null>(null),
		savedPasswordOpen = $state(false),
		normalizedQuery = $derived(workspace.accountSettingsQuery.trim().toLowerCase()),
		terms = $derived(searchTerms(normalizedQuery)),
		visibleCategories = $derived(
			categories.filter((category) =>
				category.sections.some(
					(section) => filterFields(category, section).length > 0,
				),
			),
		),
		visibleAccountDetailsFields = $derived(
			new Set<AccountDetailsFieldId>(
				accountDetailsFields
					.filter(
						(field) =>
							terms.length === 0 ||
							matches(`${pages[0].search} ${field.search}`),
					)
					.map((field) => field.id),
			),
		),
		showBlockedUsers = $derived(
			terms.length === 0 ||
				matches(
					`${privacyLabel} ${blockedUsersPage.label} ${blockedUsersPage.search}`,
				),
		),
		visibleSubpages = $derived([
			...visibleCategories.map((category) => ({
				id: category.id,
				label: category.label,
			})),
			...(showBlockedUsers ? [blockedUsersPage] : []),
		]),
		visiblePages = $derived(
			pages.filter((page) =>
				page.id === "details"
					? visibleAccountDetailsFields.size > 0
					: page.id === "privacy"
						? visibleSubpages.length > 0
						: terms.length === 0 || matches(`${page.label} ${page.search}`),
			),
		),
		activePage = $derived(
			visiblePages.find((page) => page.id === workspace.accountSettingsPage) ??
				visiblePages[0],
		),
		activeSubpage = $derived(
			activePage?.id === "privacy"
				? (visibleSubpages.find(
						(subpage) => subpage.id === workspace.accountSettingsCategory,
					) ?? visibleSubpages[0])
				: undefined,
		),
		activeCategory = $derived(
			visibleCategories.find((category) => category.id === activeSubpage?.id) ??
				null,
		),
		blockedUsersOpen = $derived(activeSubpage?.id === blockedUsersPage.id),
		busy = $derived(
			!settingsState || settingsState.loading || settingsState.saving !== null,
		),
		activePageLoad = $derived.by((): PageLoadState | null => {
			const accountDetails = accountDetailsState,
				owned = ownedState,
				sessions = sessionsState,
				robux = robuxState,
				standing = standingState
			switch (activePage?.id) {
				case "details":
					return (
						accountDetails &&
						createPageLoadState(
							accountDetails.loading,
							!!accountDetails.snapshot,
							accountDetails.isFresh,
							() => accountDetails.refresh(),
						)
					)
				case "standing":
					return (
						standing &&
						createPageLoadState(
							standing.loading,
							!!standing.standing,
							standing.isFresh,
							() => standing.refresh(),
						)
					)
				case "servers":
					return (
						owned &&
						createPageLoadState(
							owned.loading,
							!!owned.servers,
							owned.isFresh,
							() => owned.refresh(),
						)
					)
				case "sessions":
					return (
						sessions &&
						createPageLoadState(
							sessions.loading || sessions.signingOut,
							!!sessions.sessions,
							sessions.isFresh,
							() => sessions.refresh(),
						)
					)
				case "robux":
					return (
						robux &&
						createPageLoadState(
							robux.loading,
							!!robux.transactions,
							robux.isFresh,
							() => robux.refresh(),
						)
					)
				default:
					return privacyPageLoad()
			}
		}),
		refreshing = $derived(activePageLoad?.isLoading ?? busy),
		// The setting rows show while the settings load, with placeholders for
		// their values, so that the page does not move when the values arrive.
		areSettingsLoading = $derived(
			!settingsState || (settingsState.loading && !settingsState.snapshot),
		),
		activePageKey = $derived(
			blockedUsersOpen ? blockedUsersPage.id : activePage?.id,
		)

	// The privacy page shows the blocked users or the settings of a category.
	function privacyPageLoad(): PageLoadState | null {
		const blocked = blockedState,
			settings = settingsState
		if (blockedUsersOpen) {
			return (
				blocked &&
				createPageLoadState(
					blocked.loading,
					!!blocked.users,
					blocked.isFresh,
					() => blocked.refresh(),
				)
			)
		}
		return (
			settings &&
			createPageLoadState(busy, !!settings.snapshot, settings.isFresh, () =>
				settings.refresh(),
			)
		)
	}

	$effect(() => {
		if (activePage && activePage.id !== workspace.accountSettingsPage) {
			workspace.accountSettingsPage = activePage.id
		}
		if (activeSubpage && activeSubpage.id !== workspace.accountSettingsCategory) {
			workspace.accountSettingsCategory = activeSubpage.id
		}
	})

	// Opening a page shows its kept data and requests it only when the data is
	// missing or no longer fresh. The effect runs when the open page changes,
	// not when a load ends, so that a failed load waits for Refresh.
	$effect(() => {
		void activePageKey
		void settingsState
		untrack(() => {
			const pageLoad = activePageLoad
			if (pageLoad && (!pageLoad.isReady || !pageLoad.isFresh))
				void pageLoad.refresh()
		})
	})

	$effect(() => {
		void activePage?.id
		void activeSubpage?.id
		void normalizedQuery
		const element = contentElement,
			ready = activePageLoad?.isReady ?? false,
			scrollTop = untrack(() => workspace.accountSettingsScrollTop),
			anchor = untrack(() => workspace.accountSettingsScrollAnchor)
		let canceled = false
		restoringScroll = true
		void tick().then(() => {
			if (canceled || !element || !ready) return undefined
			element.scrollTop = scrollTop
			const row =
				anchor &&
				[...element.querySelectorAll<HTMLElement>("[data-setting]")].find(
					(settingElement) => settingElement.dataset.setting === anchor.key,
				)
			if (row && anchor) {
				element.scrollTop +=
					row.getBoundingClientRect().top -
					element.getBoundingClientRect().top -
					anchor.offset
			}
			restoringScroll = false
			return undefined
		})
		return () => {
			canceled = true
		}
	})

	function matches(text: string): boolean {
		return matchesSearch(terms, text)
	}

	function selectPage(page: PageId, subpage?: string): void {
		if (
			workspace.accountSettingsPage === page &&
			(!subpage || workspace.accountSettingsCategory === subpage)
		) {
			return
		}
		resetScroll()
		workspace.accountSettingsPage = page
		if (subpage) workspace.accountSettingsCategory = subpage
	}

	function refresh(): void {
		void activePageLoad?.refresh()
	}

	function createPageLoadState(
		isLoading: boolean,
		isReady: boolean,
		isFresh: boolean,
		refreshPage: () => Promise<void>,
	): PageLoadState {
		return { isLoading, isReady, isFresh, refresh: refreshPage }
	}

	function resetScroll(): void {
		workspace.accountSettingsScrollTop = 0
		workspace.accountSettingsScrollAnchor = null
	}

	function clearSearch(): void {
		resetScroll()
		workspace.accountSettingsQuery = ""
		searchInput?.focus()
	}

	function rememberScroll(): void {
		if (restoringScroll || !contentElement) return
		workspace.accountSettingsScrollTop = contentElement.scrollTop
		const top = contentElement.getBoundingClientRect().top,
			row = [
				...contentElement.querySelectorAll<HTMLElement>("[data-setting]"),
			].find(
				(settingElement) => settingElement.getBoundingClientRect().bottom > top,
			)
		workspace.accountSettingsScrollAnchor =
			row?.dataset.setting && contentElement.scrollTop > 0
				? {
						key: row.dataset.setting,
						offset: row.getBoundingClientRect().top - top,
					}
				: null
	}

	function getSettingView(key: Key): AccountSettingView | undefined {
		return settingsState?.snapshot?.settings?.find((setting) => setting.key === key)
	}

	function computeRadioOptions(field: SettingField): SettingRadioOption[] {
		const view = getSettingView(field.key)
		if (!view?.options?.length) {
			const placeholders = [...radioPlaceholders(field.key)]
			// A read-only setting shows its current value even when it is not
			// among the placeholders.
			if (
				view?.valueState === "known" &&
				view.stringValue &&
				!placeholders.some((option) => option.value === view.stringValue)
			) {
				placeholders.splice(-1, 0, {
					label: view.valueLabel,
					value: view.stringValue,
				})
			}
			return placeholders.map((option) => ({
				label: option.label,
				value: option.value,
				disabled: true,
				reason:
					view?.unavailableReason ||
					"This setting is unavailable for this account.",
			}))
		}
		return (view?.options ?? []).flatMap((option) =>
			option.stringValue == null
				? []
				: [
						{
							value: option.stringValue,
							label: option.label,
							disabled: !view?.editable || !option.enabled,
							reason: option.reason || view?.unavailableReason || "",
						},
					],
		)
	}

	function computeFieldDisabled(field: SettingField): boolean {
		const view = getSettingView(field.key)
		if (busy || settingsState?.refreshRequired || !view?.editable) return true
		return (
			field.type === "toggle" &&
			!getToggleOption(field.key, !isToggleChecked(view))?.enabled
		)
	}

	function isToggleChecked(view: AccountSettingView): boolean {
		return view.boolValue ?? view.stringValue === getToggleOnString(view.key)
	}

	function getToggleOption(
		key: Key,
		checked: boolean,
	): AccountSettingOption | undefined {
		const view = getSettingView(key)
		if (view?.boolValue != null) {
			return view.options?.find((option) => option.boolValue === checked)
		}
		const toggleString = checked ? getToggleOnString(key) : getToggleOffString(key)
		return view?.options?.find((option) => option.stringValue === toggleString)
	}
	function getToggleOnString(key: Key): string {
		switch (key) {
			case Key.SettingGameChat:
			case Key.SettingDirectGameChat:
				return "AllUsers"
			case Key.SettingParty:
				return "AllConnections"
			case Key.SettingActivityUpdates:
				return "Yes"
			case Key.SettingPhoneDiscovery:
				return "Discoverable"
			default:
				return "Enabled"
		}
	}

	function getToggleOffString(key: Key): string {
		switch (key) {
			case Key.SettingGameChat:
			case Key.SettingDirectGameChat:
			case Key.SettingParty:
				return "NoOne"
			case Key.SettingActivityUpdates:
				return "No"
			case Key.SettingPhoneDiscovery:
				return "NotDiscoverable"
			default:
				return "Disabled"
		}
	}

	async function handleToggle(key: Key, checked: boolean): Promise<void> {
		const view = getSettingView(key),
			option = getToggleOption(key, checked)
		if (!view?.editable || !option?.enabled || !settingsState) return
		await settingsState.save(view, option)
	}

	async function handleRadioSelect(key: Key, value: string): Promise<void> {
		const view = getSettingView(key),
			option = view?.options?.find(
				(listedOption) => listedOption.stringValue === value,
			)
		if (!view?.editable || !option?.enabled || !settingsState) return
		await settingsState.save(view, option)
	}

	async function handleSaveValue(
		key: Key,
		value: AccountSettingValue,
	): Promise<void> {
		const view = getSettingView(key)
		if (!view?.editable || !settingsState) return
		await settingsState.save(view, value)
	}

	function filterFields(
		category: SettingCategory,
		section: SettingSection,
	): SettingField[] {
		if (
			terms.length === 0 ||
			matches(`${privacyLabel} ${category.label} ${category.search}`)
		) {
			return section.fields
		}
		return section.fields.filter((field) =>
			matches(`${field.label} ${field.description} ${section.title}`),
		)
	}

	onMount(() => {
		const settings = new AccountSettingsState(
			store.selectedAccount.id,
			store,
			notifications,
		)
		const accountDetails = new AccountDetailsState(store.selectedAccount.id, store),
			blocked = new BlockedUsersState(store.selectedAccount.id, store),
			owned = new OwnedPrivateServersState(store.selectedAccount.id, store),
			sessions = new AccountSessionsState(
				store.selectedAccount.id,
				store,
				notifications,
			)
		settingsState = settings
		accountDetailsState = accountDetails
		blockedState = blocked
		ownedState = owned
		sessionsState = sessions
		const robux = new RobuxHistoryState(store.selectedAccount.id, store)
		robuxState = robux
		const standing = new AccountStandingState(store.selectedAccount.id, store)
		standingState = standing
		return () => {
			settings.dispose()
			accountDetails.dispose()
			blocked.dispose()
			owned.dispose()
			sessions.dispose()
			robux.dispose()
			standing.dispose()
		}
	})

	notifyErrors("Settings not loaded", () => settingsState?.error ?? "")
	notifyErrors(
		"Some settings not loaded",
		() => settingsState?.snapshot?.sectionErrors?.[0]?.message ?? "",
	)
</script>

<section class="settings-page" aria-labelledby="account-settings-title">
	<ProfilePageHeader
		titleId="account-settings-title"
		title="Account settings"
		subtitle={`@${store.selectedAccount.username}`}>
		<button
			class="button-ghost"
			type="button"
			aria-label="Refresh settings"
			data-tooltip="Refresh settings"
			disabled={refreshing}
			onclick={refresh}>
			<RefreshIcon isRefreshing={refreshing} />
		</button>
	</ProfilePageHeader>

	<div
		class="settings-layout"
		style={`--sidebar-width: ${workspace.accountSettingsSidebarWidth}px;`}>
		<div class="settings-sidebar">
			<div class="m-3 search-field">
				<Icon svg={magnifyingGlassIcon} size={16} aria-hidden="true" />
				<input
					bind:value={workspace.accountSettingsQuery}
					bind:this={searchInput}
					oninput={resetScroll}
					type="search"
					aria-label="Search settings"
					placeholder="Search settings" />
				{#if workspace.accountSettingsQuery}
					<button
						type="button"
						aria-label="Clear search"
						onclick={clearSearch}>
						<Icon svg={xIcon} size={14} aria-hidden="true" />
					</button>
				{/if}
			</div>
			<nav class="settings-nav" aria-label="Account settings pages">
				{#each visiblePages as page (page.id)}
					<button
						class="nav-item"
						type="button"
						aria-current={activePage?.id === page.id && !activeSubpage
							? "page"
							: undefined}
						data-current-branch={activePage?.id === page.id && activeSubpage
							? true
							: undefined}
						data-tooltip={page.label}
						data-tooltip-side="right"
						onclick={() => selectPage(page.id)}>
						<Icon svg={page.icon} size={16} aria-hidden="true" />
						<span>{page.label}</span>
					</button>
					{#if page.id === "privacy"}
						<div
							class="ml-4 flex flex-col gap-1 border-l border-line-subtle pl-1.5"
							role="group"
							aria-label={page.label}>
							{#each visibleSubpages as subpage (subpage.id)}
								<button
									class="nav-item"
									type="button"
									aria-current={activeSubpage?.id === subpage.id
										? "page"
										: undefined}
									data-tooltip={subpage.label}
									data-tooltip-side="right"
									onclick={() => selectPage("privacy", subpage.id)}>
									<span>{subpage.label}</span>
								</button>
							{/each}
						</div>
					{/if}
				{/each}
			</nav>
		</div>
		<SidebarResizer
			bind:width={workspace.accountSettingsSidebarWidth}
			name="account settings"
			minimumWidth={accountSubpageSidebarMinimumWidth} />

		<section
			bind:this={contentElement}
			onscroll={rememberScroll}
			class="settings-content"
			data-load-more-root
			aria-label="Account settings content">
			{#key `${activePage?.id}:${activeSubpage?.id}:${normalizedQuery}`}
				{#if !activePage}
					<NoMatchingSettings onClearSearch={clearSearch} />
				{:else if activePage.id === "details"}
					<h2>Account details</h2>
					{#if accountDetailsState}
						<AccountDetailsPanel
							details={accountDetailsState}
							account={store.selectedAccount}
							visible={visibleAccountDetailsFields}
							onSavedPassword={() => (savedPasswordOpen = true)}
							onEdit={(kind) => (editing = kind)} />
					{/if}
				{:else if activePage.id === "standing"}
					<h2>Account standing</h2>
					{#if standingState}<AccountStandingPanel
							standing={standingState}
							account={store.selectedAccount}
							{notifications} />{/if}
				{:else if activePage.id === "servers"}
					<h2>Private servers</h2>
					{#if ownedState}
						<OwnedPrivateServersList
							owned={ownedState}
							username={store.selectedAccount.username}
							onManage={(server) => (managingServer = server)} />
					{/if}
				{:else if activePage.id === "robux"}
					<h2>Robux history</h2>
					{#if robuxState}<RobuxHistoryList history={robuxState} />{/if}
				{:else if activePage.id === "sessions"}
					<h2>Sessions</h2>
					{#if sessionsState}
						<AccountSessionsList
							sessions={sessionsState}
							username={store.selectedAccount.username}
							onSignOut={() => (signOutOpen = true)} />
					{/if}
				{:else}
					<h2>{activeSubpage?.label}</h2>
					{#if !activeCategory}
						{#if blockedState}
							<BlockedUsersList blocked={blockedState} />
						{/if}
					{:else}
						{#each activeCategory.sections as section (section.id)}
							{const matchingFields = $derived(
								filterFields(activeCategory, section),
							)}
							{#if matchingFields.length > 0}
								<section
									class="settings-section"
									aria-labelledby={section.title !==
									activeCategory.label
										? `section-title-${section.id}`
										: undefined}>
									{#if section.title !== activeCategory.label}
										<h3 id={`section-title-${section.id}`}>
											{section.title}
										</h3>
									{/if}
									<div class="settings-rows">
										{#each matchingFields as field (field.key)}
											{const view = $derived(
												getSettingView(field.key),
											)}
											{const fieldDisabled = $derived(
												computeFieldDisabled(field),
											)}
											{const fieldOptions = $derived(
												computeRadioOptions(field),
											)}
											{const isSaving = $derived(
												settingsState?.saving === field.key,
											)}
											{const fieldError = $derived(
												settingsState?.feedback?.key ===
													field.key &&
													!settingsState.feedback.success
													? settingsState.feedback.message
													: "",
											)}
											<AccountSettingRow
												id={field.key}
												label={field.label}
												description={field.description}
												type={field.type}
												{view}
												disabled={fieldDisabled}
												isLoading={areSettingsLoading}
												saving={isSaving}
												radioOptions={fieldOptions}
												error={fieldError}
												onToggle={(checked) =>
													void handleToggle(
														field.key,
														checked,
													)}
												onRadioSelect={(value) =>
													void handleRadioSelect(
														field.key,
														value,
													)}
												onSaveValue={(value) =>
													void handleSaveValue(
														field.key,
														value,
													)} />
										{/each}
									</div>
								</section>
							{/if}
						{/each}
					{/if}
				{/if}
			{/key}
		</section>
	</div>
</section>

{#if editing}
	<AccountEditDialog
		account={store.selectedAccount}
		kind={editing}
		{notifications}
		onSaved={() => void accountDetailsState?.refresh()}
		onClose={() => (editing = null)} />
{/if}

{#if managingServer && store.vault.unlocked}
	<PrivateServerDialog
		accountId={store.selectedAccount.id}
		username={store.selectedAccount.username}
		privateServerId={managingServer.privateServerId}
		name={managingServer.name}
		gameName={managingServer.gameName}
		{notifications}
		onChanged={(settings) => ownedState?.update(settings)}
		onClose={() => (managingServer = null)} />
{/if}

{#if signOutOpen && sessionsState && store.vault.unlocked}
	<SignOutSessionsDialog
		account={store.selectedAccount}
		sessions={sessionsState}
		onClose={() => (signOutOpen = false)} />
{/if}

{#if savedPasswordOpen && store.vault.unlocked}
	{#key store.selectedAccount.id}
		<SavedPasswordDialog
			account={store.selectedAccount}
			{notifications}
			onClose={() => (savedPasswordOpen = false)} />
	{/key}
{/if}
