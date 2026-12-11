import { Browser, Events } from "@wailsio/runtime"
import {
	copyFailureMessage,
	copyLines,
	copyText,
	notifyCopyFailure,
} from "../shared/clipboard"
import { createContext } from "svelte"
import { accountBackend, GameSection } from "../backend/bridge"
import type {
	Game,
	GamePlace,
	GameServerPage,
	GameServerRecordPage,
	ListedPrivateServerPage,
	PrivateServerPage,
} from "../backend/bridge"
import type { AccountStore } from "../accounts/account-store.svelte"
import type { NotificationCenter } from "../notifications/notification-center.svelte"
import { detailsKeepMs, isFresh } from "../shared/freshness"
import {
	PlaceServers,
	ServerPageCache,
	type ServerSource,
} from "./game-servers-state.svelte"
import { errorMessage } from "../shared/errors"
import { matchesSearch, searchTerms } from "../shared/search"
import { UniverseBadges } from "./game-badges-state.svelte"
import { UniverseDeveloperProducts } from "./developer-products-state.svelte"
import { UniverseGamePasses } from "./game-passes-state.svelte"
import { ListSelection } from "../shared/list-selection.svelte"
import { menuPointFor } from "../shared/transitions"
import { robloxGameUrl } from "../shared/roblox-pages"
import type { PageLocationKeys } from "../layout/page-history"
import { pageSidebarMinimumWidth } from "../layout/sidebar-widths"
import { withGameCountChange } from "./game-roblox-actions.svelte"
import type { GameCountChange } from "./game-roblox-actions.svelte"

// Roblox serves these parts of the game details from their own endpoints, so
// they load beside the main details and fill in as they arrive.
const gameSectionFields: { section: GameSection; fields: (keyof Game)[] }[] = [
	{ section: GameSection.GameSectionVotes, fields: ["upVotes", "downVotes"] },
	{
		section: GameSection.GameSectionMaturity,
		fields: ["maturity", "maturityDescriptors"],
	},
	{ section: GameSection.GameSectionCommunication, fields: ["communication"] },
	{ section: GameSection.GameSectionAvatarRules, fields: ["avatarRules"] },
	{ section: GameSection.GameSectionVersions, fields: ["versions"] },
	{ section: GameSection.GameSectionLanguages, fields: ["languages"] },
	{ section: GameSection.GameSectionPrivateServers, fields: ["privateServers"] },
]

const allGameSections = gameSectionFields.map(({ section }) => section)

// A subplace shows only its own versions. Its other sections belong to its
// universe, which its root place shows.
const subplaceGameSections = [GameSection.GameSectionVersions]

function gameSectionsFor(game: Game | null): GameSection[] {
	return game?.rootPlace ? subplaceGameSections : allGameSections
}

function pickSectionFields(game: Game, sections: GameSection[]): Partial<Game> {
	return Object.fromEntries(
		gameSectionFields
			.filter(({ section }) => sections.includes(section))
			.flatMap(({ fields }) => fields.map((field) => [field, game[field]])),
	)
}

export interface GameMenu {
	place: GamePlace
	x: number
	y: number
	// isFromProfile is true when the More actions button of the profile opens
	// the menu. The menu then leaves out what the profile already shows.
	isFromProfile: boolean
}

function creatorLabel(place: GamePlace): string {
	if (!place.creatorName) return ""
	return place.creatorType === "User" ? `@${place.creatorName}` : place.creatorName
}

export function creatorByline(place: GamePlace): string {
	const creator = creatorLabel(place)
	return creator ? `by ${creator}` : "Unknown creator"
}

// GameCopyField names a detail of a place that the selection copies.
export type GameCopyField = "name" | "placeId" | "universeId" | "link"

const gameCopyLabels: Record<GameCopyField, string> = {
	name: "Game name",
	placeId: "Place ID",
	universeId: "Universe ID",
	link: "Game link",
}

function gameCopyValue(place: GamePlace, field: GameCopyField): string {
	if (field === "name") return place.name
	if (field === "placeId") return String(place.placeId)
	if (field === "universeId") return String(place.universeId)
	return robloxGameUrl(place.placeId)
}

function countedPlaces(count: number): string {
	return `${count} ${count === 1 ? "place" : "places"}`
}

// GameDetailsPage names a page that opens in place of the game details.
export type GameDetailsPage = "servers" | "badges" | "gamePasses"

// GamesLocation is what Games shows: the list, the search, and the place and
// page that it opened. Its history goes back to it.
interface GamesLocation {
	mode: "search" | "bookmarks"
	searchedText: string
	place: GamePlace | null
	detailsPage: "details" | GameDetailsPage
}

export function gamesLocationKeys(location: GamesLocation): PageLocationKeys {
	return {
		context: `${location.mode}:${location.searchedText}`,
		selection: location.place
			? `${location.place.placeId}:${location.detailsPage}`
			: "",
	}
}

export const [getGamesStore, setGamesStore] = createContext<GamesStore>()

// StoreView names the list that the Game passes page shows.
export type StoreView = "gamePasses" | "developerProducts"

export class GamesStore {
	sidebarCollapsed = $state(false)
	sidebarWidth = $state(pageSidebarMinimumWidth)
	mode = $state<"search" | "bookmarks">("bookmarks")
	query = $state("")
	bookmarksQuery = $state("")
	searchedText = $state("")
	results = $state<GamePlace[]>([])
	bookmarks = $state<GamePlace[]>([])
	selected = $state<GamePlace | null>(null)
	game = $state<Game | null>(null)
	detailsPage = $state<"details" | GameDetailsPage>("details")
	// The game pass opened from another page.
	highlightedGamePassId = $state<number | null>(null)
	storeView = $state<StoreView>("gamePasses")
	serverSource = $state<ServerSource>("roblox")
	menu = $state<GameMenu | null>(null)
	readonly selection = new ListSelection<number>()
	searching = $state(false)
	loadMoreFailed = $state(false)
	loadingDetails = $state(false)
	loadingBookmarks = $state(false)
	bookmarksLoaded = $state(false)
	savingBookmark = $state(false)
	savingNickname = $state(false)
	nicknameRequest = $state<number | null>(null)
	nextPageToken = $state("")
	error = $state("")
	errorTitle = $state("")
	searchError = $state("")
	detailsError = $state("")
	#sessionId = ""
	#epoch = 0
	#pendingMetadata = new Map<number, GamePlace>()
	#removeMetadataListener: (() => void) | null = null
	#searchRequest: ReturnType<typeof accountBackend.SearchGames> | null = null
	loadedGameSections = $state<GameSection[]>([])
	loadingGameSections = $state<GameSection[]>([])
	#detailsRequest: ReturnType<typeof accountBackend.GetGame> | null = null
	#sectionLoadCount = 0
	#pendingSectionFields: Partial<Game> = {}
	readonly #sectionRequests = new Set<
		ReturnType<typeof accountBackend.GetGameSection>
	>()
	readonly #details = new Map<
		number,
		{ game: Game; loadedSections: GameSection[]; fetchedAt: number }
	>()
	readonly serverPages = new ServerPageCache<GameServerPage>()
	readonly recordPages = new ServerPageCache<GameServerRecordPage>()
	readonly privatePages = new ServerPageCache<PrivateServerPage>()
	readonly listedPages = new ServerPageCache<ListedPrivateServerPage>()
	#placeServers: PlaceServers | null = null
	#universeBadges: UniverseBadges | null = null
	#universeGamePasses: UniverseGamePasses | null = null
	#universeDeveloperProducts: UniverseDeveloperProducts | null = null
	#bookmarksRequest: ReturnType<typeof accountBackend.ListBookmarks> | null = null
	#saveRequest:
		| ReturnType<typeof accountBackend.AddBookmark>
		| ReturnType<typeof accountBackend.RemoveBookmark>
		| ReturnType<typeof accountBackend.SetBookmarkNickname>
		| null = null
	#nicknames = $derived(
		new Map(
			this.bookmarks
				.filter((place) => place.nickname)
				.map((place) => [place.placeId, place.nickname]),
		),
	)

	constructor(private readonly notifications: NotificationCenter) {}

	setError(title: string, message: string): void {
		this.errorTitle = title
		this.error = message
	}

	get places(): GamePlace[] {
		if (this.mode !== "bookmarks") return this.results
		const terms = searchTerms(this.bookmarksQuery)
		if (terms.length === 0) return this.bookmarks
		return this.bookmarks.filter((place) =>
			matchesSearch(
				terms,
				`${place.nickname} ${place.name} ${place.creatorName}`,
			),
		)
	}

	nicknameFor(placeId: number): string {
		return this.#nicknames.get(placeId) ?? ""
	}

	displayName(place: GamePlace): string {
		return this.nicknameFor(place.placeId) || place.name
	}

	get canReorder(): boolean {
		return (
			this.mode === "bookmarks" &&
			this.bookmarksLoaded &&
			this.bookmarks.length > 1 &&
			!this.bookmarksQuery.trim() &&
			!this.savingBookmark &&
			!this.savingNickname
		)
	}

	isBookmarked(placeId: number): boolean {
		return this.bookmarks.some((place) => place.placeId === placeId)
	}

	initialize(): void {
		if (!this.#removeMetadataListener)
			this.#removeMetadataListener = Events.On("game:metadata-changed", (event) =>
				this.updateMetadata(event.data as GamePlace),
			)
		if (!this.bookmarksLoaded) void this.loadBookmarks()
	}

	show(mode: "search" | "bookmarks"): void {
		if (this.mode === mode) return
		this.selection.setSelecting(false)
		this.mode = mode
		this.error = ""
	}

	openMenu(
		event: MouseEvent | KeyboardEvent,
		place: GamePlace,
		isFromProfile: boolean,
	): void {
		event.preventDefault()
		event.stopPropagation()
		this.menu = { place, ...menuPointFor(event, 2), isFromProfile }
	}

	closeMenu(): void {
		this.menu = null
	}

	async copy(text: string | number, label: string): Promise<void> {
		this.closeMenu()
		this.error = ""
		if (
			!(await copyText(
				this.notifications,
				String(text),
				`${label} copied to clipboard.`,
			))
		) {
			this.setError("Not copied", copyFailureMessage(label))
		}
	}

	async openLink(url: string): Promise<void> {
		this.closeMenu()
		this.error = ""
		try {
			await Browser.OpenURL(url)
		} catch (error) {
			this.setError(
				"Link not opened",
				errorMessage(error, "Could not open the link. Try again."),
			)
		}
	}

	clearSearch(): void {
		void this.#searchRequest?.cancel()
		this.#searchRequest = null
		this.searching = this.loadMoreFailed = false
		this.results = []
		this.query = this.searchedText = this.nextPageToken = this.#sessionId = ""
		this.error = this.searchError = ""
		this.closeMenu()
		this.select(null)
	}

	async search(more = false): Promise<void> {
		const text = more ? this.searchedText : this.query.trim()
		if (!text || (more && (this.searching || !this.nextPageToken))) return
		void this.#searchRequest?.cancel()
		this.mode = "search"
		this.loadMoreFailed = false
		if (!more) {
			this.results = []
			this.nextPageToken = ""
			this.#sessionId = ""
			this.searchedText = text
			this.select(null)
		}
		this.searching = true
		this.error = ""
		this.searchError = ""
		const request = accountBackend.SearchGames({
			text,
			sessionId: this.#sessionId,
			pageToken: this.nextPageToken,
		})
		this.#searchRequest = request
		try {
			const page = await request
			if (this.#searchRequest !== request) return
			const seen = new Set(this.results.map((place) => place.placeId))
			this.results = [
				...this.results,
				...(page.places ?? []).filter((place) => !seen.has(place.placeId)),
			]
			this.nextPageToken = page.nextPageToken
			this.#sessionId = page.sessionId
			this.updateMetadataList(page.places)
		} catch (error) {
			if (this.#searchRequest === request) {
				const reason = errorMessage(
					error,
					"Could not load the games. Try again.",
				)
				if (more) {
					this.setError("Games not loaded", reason)
					this.loadMoreFailed = true
				} else this.searchError = reason
			}
		} finally {
			if (this.#searchRequest === request) {
				this.#searchRequest = null
				this.searching = false
			}
		}
	}

	searchFor(text: string): Promise<void> {
		this.query = text
		this.sidebarCollapsed = false
		return this.search()
	}

	async loadBookmarks(): Promise<void> {
		if (this.loadingBookmarks || this.savingBookmark || this.savingNickname) return
		this.loadingBookmarks = true
		this.error = ""
		const request = accountBackend.ListBookmarks()
		this.#bookmarksRequest = request
		try {
			const places = await request
			if (this.#bookmarksRequest !== request) return
			this.bookmarks = places ?? []
			for (const place of this.#pendingMetadata.values())
				this.updateMetadata(place)
			this.#pendingMetadata.clear()
			this.bookmarksLoaded = true
		} catch (error) {
			if (this.#bookmarksRequest === request) {
				this.setError(
					"Bookmarks not loaded",
					errorMessage(error, "Could not load the bookmarks. Try again."),
				)
			}
		} finally {
			if (this.#bookmarksRequest === request) {
				this.#bookmarksRequest = null
				this.loadingBookmarks = false
			}
		}
	}

	// serversFor returns the server lists of the place, and keeps them until
	// another place is selected.
	serversFor(place: GamePlace, accountId: number): PlaceServers {
		if (this.#placeServers?.placeId !== place.placeId) {
			this.#placeServers?.dispose()
			this.#placeServers = new PlaceServers(
				place.placeId,
				place.universeId,
				accountId,
				this,
			)
		}
		return this.#placeServers
	}

	#forgetPlaceServers(): void {
		this.#placeServers?.dispose()
		this.#placeServers = null
	}

	// badgesFor returns the badges of the universe, and keeps them until another
	// place is selected.
	badgesFor(universeId: number): UniverseBadges {
		if (this.#universeBadges?.universeId !== universeId) {
			this.#universeBadges?.dispose()
			this.#universeBadges = new UniverseBadges(universeId)
		}
		return this.#universeBadges
	}

	#forgetUniverseBadges(): void {
		this.#universeBadges?.dispose()
		this.#universeBadges = null
	}

	// gamePassesFor returns the universe's game passes, kept until another place
	// is selected.
	gamePassesFor(universeId: number, accounts: AccountStore): UniverseGamePasses {
		if (this.#universeGamePasses?.universeId !== universeId) {
			this.#universeGamePasses?.dispose()
			this.#universeGamePasses = new UniverseGamePasses(universeId, accounts)
		}
		return this.#universeGamePasses
	}

	#forgetUniverseGamePasses(): void {
		this.#universeGamePasses?.dispose()
		this.#universeGamePasses = null
	}

	// developerProductsFor returns the universe's developer products, kept until
	// another place is selected.
	developerProductsFor(universeId: number): UniverseDeveloperProducts {
		if (this.#universeDeveloperProducts?.universeId !== universeId) {
			this.#universeDeveloperProducts?.dispose()
			this.#universeDeveloperProducts = new UniverseDeveloperProducts(universeId)
		}
		return this.#universeDeveloperProducts
	}

	#forgetUniverseDeveloperProducts(): void {
		this.#universeDeveloperProducts?.dispose()
		this.#universeDeveloperProducts = null
	}

	select(place: GamePlace | null): void {
		if (place?.placeId !== this.selected?.placeId) {
			this.#forgetPlaceServers()
			this.#forgetUniverseBadges()
			this.#forgetUniverseGamePasses()
			this.#forgetUniverseDeveloperProducts()
		}
		void this.#detailsRequest?.cancel()
		this.#detailsRequest = null
		this.#cancelGameSections()
		this.loadedGameSections = []
		this.selected = place
		this.detailsPage = "details"
		this.highlightedGamePassId = null
		this.game = null
		this.detailsError = ""
		this.loadingDetails = false
		if (!place) return
		const cached = this.#details.get(place.placeId)
		if (cached && Date.now() - cached.fetchedAt < detailsKeepMs) {
			this.game = cached.game
			this.loadedGameSections = [...cached.loadedSections]
			this.selected = cached.game.place
		}
		this.revalidate()
	}

	get location(): GamesLocation {
		return {
			mode: this.mode,
			searchedText: this.mode === "search" ? this.searchedText : "",
			place: $state.snapshot(this.selected),
			detailsPage: this.detailsPage,
		}
	}

	async restoreLocation(location: GamesLocation): Promise<void> {
		this.closeMenu()
		if (location.mode === "search" && location.searchedText !== this.searchedText)
			await this.searchFor(location.searchedText)
		else {
			if (location.mode === "search") this.query = location.searchedText
			this.show(location.mode)
		}
		if (location.place?.placeId !== this.selected?.placeId)
			this.select(location.place)
		this.detailsPage = location.detailsPage
	}

	// showPlaceAsIDSearch opens a place that another page names as a search by
	// its ID, or by its universe's ID to list every place of the universe, and
	// opens the place when the search finds it. A game pass opens the place's
	// Game passes page with the pass highlighted.
	async showPlaceAsIDSearch(subject: {
		placeId: number
		universeId?: number
		gamePassId?: number
	}): Promise<void> {
		this.closeMenu()
		const text = subject.universeId
			? `universe:${subject.universeId}`
			: `id:${subject.placeId}`
		await this.searchFor(text)
		const place = this.results.find((result) => result.placeId === subject.placeId)
		// The user may have opened another result or search meanwhile.
		if (!place || this.selected || this.searchedText !== text) return
		this.select(place)
		if (!subject.gamePassId) return
		this.detailsPage = "gamePasses"
		this.storeView = "gamePasses"
		this.highlightedGamePassId = subject.gamePassId
	}

	revalidate(): void {
		const place = this.selected,
			cached = place && this.#details.get(place.placeId)
		if (place && !(cached && isFresh(cached.fetchedAt))) void this.refreshDetails()
	}

	isGameSectionPending(section: GameSection): boolean {
		return (
			!this.loadedGameSections.includes(section) &&
			this.loadingGameSections.includes(section)
		)
	}

	async refreshDetails(): Promise<void> {
		const place = this.selected
		if (!place || this.loadingDetails) return
		this.loadingDetails = true
		this.detailsError = ""
		const request = accountBackend.GetGame(place.universeId, place.placeId)
		this.#detailsRequest = request
		// The sections load beside the details, so a place that was opened
		// before uses what it was then, and a new subplace learns it later.
		const knownGame = this.game?.place.placeId === place.placeId ? this.game : null,
			sectionLoad = place.universeId
				? this.#loadGameSections(
						place.universeId,
						place.placeId,
						gameSectionsFor(knownGame),
					)
				: null
		try {
			const game = await request
			if (this.#detailsRequest !== request) return
			const previousGame =
					this.game?.place.placeId === game.place.placeId ? this.game : null,
				merged = {
					...game,
					...(previousGame
						? pickSectionFields(previousGame, this.loadedGameSections)
						: {}),
					...this.#pendingSectionFields,
				}
			this.#pendingSectionFields = {}
			this.game = merged
			this.#remember(merged)
			this.selected = {
				...game.place,
				nickname: this.nicknameFor(game.place.placeId),
			}
			this.updateMetadata(game.place)
			if (!sectionLoad) {
				void this.#loadGameSections(
					game.place.universeId,
					game.place.placeId,
					gameSectionsFor(game),
				)
			}
		} catch (error) {
			if (this.#detailsRequest === request) {
				this.detailsError = errorMessage(
					error,
					"Could not load the game details. Try again.",
				)
				this.#cancelGameSections()
			}
		} finally {
			if (this.#detailsRequest === request) {
				this.#detailsRequest = null
				this.loadingDetails = false
			}
		}
	}

	// A failed section keeps its last values. The details show it as unavailable
	// when it never loaded, and the backend logs why.
	async #loadGameSections(
		universeId: number,
		placeId: number,
		sections: GameSection[],
	): Promise<void> {
		this.#cancelGameSections()
		const loadCount = this.#sectionLoadCount,
			isCurrentLoad = () =>
				loadCount === this.#sectionLoadCount &&
				this.selected?.placeId === placeId
		this.loadingGameSections = [...sections]
		await Promise.allSettled(
			sections.map(async (section) => {
				const request = accountBackend.GetGameSection(
					universeId,
					placeId,
					section,
				)
				this.#sectionRequests.add(request)
				try {
					const sectionGame = await request
					if (!isCurrentLoad()) return
					const sectionFields = pickSectionFields(sectionGame, [section])
					if (!this.loadedGameSections.includes(section)) {
						this.loadedGameSections.push(section)
					}
					if (this.game?.place.placeId === placeId) {
						this.game = { ...this.game, ...sectionFields }
						this.#remember(this.game)
					} else {
						this.#pendingSectionFields = {
							...this.#pendingSectionFields,
							...sectionFields,
						}
					}
				} catch {
					// The backend logs the failure, and the details show the part as unavailable.
				} finally {
					this.#sectionRequests.delete(request)
					if (isCurrentLoad()) {
						this.loadingGameSections = this.loadingGameSections.filter(
							(loadingSection) => loadingSection !== section,
						)
					}
				}
			}),
		)
	}

	#cancelGameSections(): void {
		this.#sectionLoadCount++
		for (const request of this.#sectionRequests) void request.cancel()
		this.#sectionRequests.clear()
		this.#pendingSectionFields = {}
		this.loadingGameSections = []
	}

	updateMetadataList(places: GamePlace[] | null): void {
		for (const place of places ?? []) this.updateMetadata(place)
	}

	updateMetadata(place: GamePlace): void {
		if (this.loadingBookmarks) this.#pendingMetadata.set(place.placeId, place)
		const replace = (item: GamePlace): GamePlace =>
			item.placeId === place.placeId
				? { ...place, nickname: item.nickname }
				: item
		const cached = this.#details.get(place.placeId)
		if (cached) cached.game = { ...cached.game, place: replace(cached.game.place) }
		this.results = this.results.map(replace)
		this.bookmarks = this.bookmarks.map(replace)
		if (this.selected) this.selected = replace(this.selected)
		if (this.game?.place.placeId === place.placeId)
			this.game = { ...this.game, place: replace(this.game.place) }
		if (this.menu) this.menu = { ...this.menu, place: replace(this.menu.place) }
	}

	changeGameCounts(universeId: number, change: GameCountChange): void {
		const game = this.game
		if (!game || game.place.universeId !== universeId) return
		this.game = withGameCountChange(game, change)
		this.#remember(this.game)
	}

	#remember(game: Game): void {
		const now = Date.now()
		for (const [placeId, entry] of this.#details) {
			if (now - entry.fetchedAt >= detailsKeepMs) this.#details.delete(placeId)
		}
		this.#details.set(game.place.placeId, {
			game,
			loadedSections: [...this.loadedGameSections],
			fetchedAt: now,
		})
	}

	async toggleBookmark(place: GamePlace): Promise<void> {
		const epoch = this.#epoch
		this.closeMenu()
		if (this.savingBookmark || this.savingNickname || !this.bookmarksLoaded) return
		const removing = this.isBookmarked(place.placeId)
		this.savingBookmark = true
		this.error = ""
		try {
			if (removing) {
				this.#saveRequest = accountBackend.RemoveBookmark(place.placeId)
				await this.#saveRequest
				if (this.#epoch !== epoch) return
				this.bookmarks = this.bookmarks.filter(
					(bookmark) => bookmark.placeId !== place.placeId,
				)
			} else {
				const request = accountBackend.AddBookmark(place.placeId)
				this.#saveRequest = request
				const saved = await request
				if (this.#epoch !== epoch) return
				this.bookmarks = [
					saved,
					...this.bookmarks.filter(
						(bookmark) => bookmark.placeId !== saved.placeId,
					),
				]
			}
		} catch (error) {
			if (this.#epoch === epoch) {
				this.setError(
					"Bookmarks not changed",
					errorMessage(error, "Could not update the bookmarks. Try again."),
				)
			}
		} finally {
			if (this.#epoch === epoch) {
				this.#saveRequest = null
				this.savingBookmark = false
			}
		}
	}

	// selectedPlaces are the selected places of the list that the page shows,
	// including those that its search hides.
	get selectedPlaces(): GamePlace[] {
		return (this.mode === "bookmarks" ? this.bookmarks : this.results).filter(
			(place) => this.selection.has(place.placeId),
		)
	}

	setSelecting(isSelecting: boolean): void {
		this.selection.setSelecting(isSelecting)
		if (isSelecting) this.closeMenu()
	}

	async copySelectedField(field: GameCopyField): Promise<void> {
		const places = this.selectedPlaces.filter(
				(place) => field !== "universeId" || place.universeId,
			),
			label = gameCopyLabels[field]
		if (places.length === 0) return
		if (
			!(await copyLines(
				this.notifications,
				places.map((place) => gameCopyValue(place, field)),
				label,
				"games",
			))
		) {
			notifyCopyFailure(this.notifications, label)
		}
	}

	// setSelectedBookmarks adds the selected places to the bookmarks, or
	// removes them. Each place saves on its own, so the places that saved
	// before a failure stay saved, and the bookmarks load again to show the
	// stored order.
	async setSelectedBookmarks(isBookmarked: boolean): Promise<boolean> {
		const epoch = this.#epoch,
			placeIds = this.selectedPlaces
				.filter((place) => this.isBookmarked(place.placeId) !== isBookmarked)
				.map((place) => place.placeId)
		if (
			placeIds.length === 0 ||
			this.savingBookmark ||
			this.savingNickname ||
			!this.bookmarksLoaded
		)
			return false
		this.closeMenu()
		this.savingBookmark = true
		this.error = ""
		const saves = await Promise.allSettled(
			placeIds.map((placeId) =>
				isBookmarked
					? accountBackend.AddBookmark(placeId)
					: accountBackend.RemoveBookmark(placeId),
			),
		)
		if (this.#epoch !== epoch) return false
		this.savingBookmark = false
		const failure = saves.find((save) => save.status === "rejected"),
			savedCount = saves.filter((save) => save.status === "fulfilled").length
		if (failure) {
			this.setError(
				"Bookmarks not changed",
				errorMessage(
					failure.reason,
					"Could not update the bookmarks. Try again.",
				),
			)
		}
		if (savedCount > 0) {
			this.notifications.show({
				id: "games-bulk-bookmarks",
				title: isBookmarked ? "Bookmarks added" : "Bookmarks removed",
				tone: "success",
				message: `${countedPlaces(savedCount)} ${isBookmarked ? "bookmarked" : "removed from bookmarks"}.`,
			})
			await this.loadBookmarks()
		}
		return !failure
	}

	async moveBookmark(
		placeId: number,
		targetId: number,
		after: boolean,
	): Promise<void> {
		const epoch = this.#epoch,
			previous = this.bookmarks,
			moved = previous.find((place) => place.placeId === placeId),
			next = previous.filter((place) => place.placeId !== placeId),
			targetIndex = next.findIndex((place) => place.placeId === targetId)
		if (!this.canReorder || !moved || targetIndex < 0) return
		next.splice(targetIndex + (after ? 1 : 0), 0, moved)
		if (next.every((place, index) => place.placeId === previous[index]?.placeId)) {
			return
		}
		this.closeMenu()
		this.bookmarks = next
		this.savingBookmark = true
		this.error = ""
		try {
			const request = accountBackend.ReorderBookmarks(
				next.map((place) => place.placeId),
			)
			this.#saveRequest = request
			await request
		} catch (error) {
			if (this.#epoch === epoch) {
				this.bookmarks = previous
				this.setError(
					"Bookmarks not moved",
					errorMessage(error, "Could not reorder the bookmarks. Try again."),
				)
			}
		} finally {
			if (this.#epoch === epoch) {
				this.#saveRequest = null
				this.savingBookmark = false
			}
		}
	}

	editNickname(place: GamePlace): void {
		this.closeMenu()
		if (this.selected?.placeId !== place.placeId) this.select(place)
		this.nicknameRequest = place.placeId
	}

	async saveNickname(place: GamePlace, nickname: string): Promise<boolean> {
		const epoch = this.#epoch,
			current = this.bookmarks.find(
				(bookmark) => bookmark.placeId === place.placeId,
			)
		if (!current || this.savingBookmark || this.savingNickname) return false
		if (current.nickname === nickname.trim()) return true
		this.savingNickname = true
		this.error = ""
		try {
			const request = accountBackend.SetBookmarkNickname(
				current.placeId,
				nickname,
			)
			this.#saveRequest = request
			const saved = await request
			if (this.#epoch !== epoch) return false
			this.bookmarks = this.bookmarks.map((bookmark) =>
				bookmark.placeId === current.placeId
					? { ...bookmark, nickname: saved }
					: bookmark,
			)
			return true
		} catch (error) {
			if (this.#epoch === epoch) {
				this.setError(
					"Nickname not saved",
					errorMessage(error, "Could not save the nickname. Try again."),
				)
			}
			return false
		} finally {
			if (this.#epoch === epoch) {
				this.#saveRequest = null
				this.savingNickname = false
			}
		}
	}

	reset(): void {
		this.#removeMetadataListener?.()
		this.#removeMetadataListener = null
		this.#epoch++
		this.#pendingMetadata.clear()
		void this.#searchRequest?.cancel()
		void this.#detailsRequest?.cancel()
		this.#cancelGameSections()
		this.loadedGameSections = []
		void this.#bookmarksRequest?.cancel()
		void this.#saveRequest?.cancel()
		this.#searchRequest = null
		this.#detailsRequest = null
		this.#details.clear()
		this.#forgetPlaceServers()
		this.#forgetUniverseBadges()
		this.#forgetUniverseGamePasses()
		this.#forgetUniverseDeveloperProducts()
		this.serverPages.clear()
		this.recordPages.clear()
		this.privatePages.clear()
		this.listedPages.clear()
		this.#bookmarksRequest = null
		this.#saveRequest = null
		this.searching =
			this.loadMoreFailed =
			this.loadingDetails =
			this.loadingBookmarks =
			this.savingBookmark =
			this.savingNickname =
				false
		this.bookmarksLoaded = false
		this.results = []
		this.bookmarks = []
		this.selected = this.game = this.menu = this.nicknameRequest = null
		this.selection.setSelecting(false)
		this.query = this.searchedText = this.nextPageToken = this.#sessionId = ""
		this.bookmarksQuery = ""
		this.mode = "bookmarks"
		this.detailsPage = "details"
		this.highlightedGamePassId = null
		this.storeView = "gamePasses"
		this.serverSource = "roblox"
		this.error = this.searchError = this.detailsError = ""
	}
}
