package games

import (
	"net/url"
	"strconv"
	"strings"
)

const (
	MaxBookmarkNicknameLength  = 50
	MaxPrivateServerNameLength = 50
)

type Place struct {
	PlaceID         int64  `json:"placeId"`
	UniverseID      int64  `json:"universeId"`
	Name            string `json:"name"`
	CreatorID       int64  `json:"creatorId"`
	CreatorName     string `json:"creatorName"`
	CreatorType     string `json:"creatorType"`
	CreatorVerified bool   `json:"creatorVerified"`
	IconURL         string `json:"iconUrl"`
	Nickname        string `json:"nickname"`
}

// GameSection names one part of the game details that Roblox serves from its
// own endpoint. The frontend reads each part after the main details so that
// the main details do not wait for them.
type GameSection string

const (
	GameSectionVotes          GameSection = "votes"
	GameSectionMaturity       GameSection = "maturity"
	GameSectionAvatarRules    GameSection = "avatarRules"
	GameSectionCommunication  GameSection = "communication"
	GameSectionVersions       GameSection = "versions"
	GameSectionLanguages      GameSection = "languages"
	GameSectionPrivateServers GameSection = "privateServers"
	GameSectionVisibility     GameSection = "visibility"
)

type UserGameList string

const (
	UserGameListFavorites UserGameList = "favorites"
	UserGameListCreated   UserGameList = "created"
)

type PlaceSummary struct {
	Place     Place  `json:"place"`
	RootPlace *Place `json:"rootPlace"`
}

type Game struct {
	Place               Place          `json:"place"`
	RootPlace           *Place         `json:"rootPlace"`
	Description         string         `json:"description"`
	Playing             int64          `json:"playing"`
	Visits              int64          `json:"visits"`
	Favorites           int64          `json:"favorites"`
	UpVotes             int64          `json:"upVotes"`
	DownVotes           int64          `json:"downVotes"`
	MaxPlayers          int64          `json:"maxPlayers"`
	Price               int64          `json:"price"`
	Genre               string         `json:"genre"`
	Subgenre            string         `json:"subgenre"`
	AvatarType          string         `json:"avatarType"`
	Maturity            string         `json:"maturity"`
	MaturityDescriptors []string       `json:"maturityDescriptors"`
	AvatarRules         *AvatarRules   `json:"avatarRules"`
	Communication       *Communication `json:"communication"`
	Versions            *PlaceVersions `json:"versions"`
	Languages           []string       `json:"languages"`
	// IsUnlisted reports that the games API no longer lists the game, such
	// as one that Roblox banned or put under review. Its details come from
	// the develop API, which lists no player, visit, or favorite counts.
	IsUnlisted     bool `json:"isUnlisted"`
	CopyingAllowed bool `json:"copyingAllowed"`
	// IsOfficiallyLicensed and IsCommunityLicensed report that the game uses
	// an intellectual property under a license that Roblox lists.
	IsOfficiallyLicensed bool `json:"isOfficiallyLicensed"`
	IsCommunityLicensed  bool `json:"isCommunityLicensed"`
	// PrivateServers is nil until its section loads.
	PrivateServers *PrivateServerOffer `json:"privateServers"`
	// IsPublic reports a public game, and IsArchived a game that its creator
	// archived. Both are nil until their section loads.
	IsPublic    *bool `json:"isPublic"`
	IsArchived  *bool `json:"isArchived"`
	CreatedAtMs int64 `json:"createdAtMs"`
	UpdatedAtMs int64 `json:"updatedAtMs"`
}

type AvatarRules struct {
	CustomAnimationsAllowed bool `json:"customAnimationsAllowed"`
	ItemOverrides           int  `json:"itemOverrides"`
}

// PrivateServerOffer tells whether players can buy a private server of the
// game, and for how much.
type PrivateServerOffer struct {
	IsAvailable  bool  `json:"isAvailable"`
	PriceInRobux int64 `json:"priceInRobux"`
}

type Communication struct {
	VoiceChat bool `json:"voiceChat"`
	Camera    bool `json:"camera"`
}

// Playability tells whether the account can join the game. Label names the
// reason for a game that the account cannot join in a few words, and Message
// explains it in a sentence.
type Playability struct {
	IsPlayable bool   `json:"isPlayable"`
	Label      string `json:"label"`
	Message    string `json:"message"`
}

type MediaKind string

const (
	MediaKindImage MediaKind = "image"
	// MediaKindVideo is a video that Roblox hosts, which plays in the app.
	MediaKindVideo MediaKind = "video"
	// MediaKindYouTubeVideo is a YouTube video, which opens in the browser.
	MediaKindYouTubeVideo MediaKind = "youTubeVideo"
)

// Media is one image or video that a game shows on its page, in the order
// that its creator set. ImageURL is a 16:9 preview, and is empty when Roblox
// has not rendered it. ImageAssetID names the original of an image,
// VideoAssetID a video that Roblox hosts, and VideoPageURL the page of a
// YouTube video.
type Media struct {
	Kind         MediaKind `json:"kind"`
	ImageURL     string    `json:"imageUrl"`
	ImageAssetID int64     `json:"imageAssetId"`
	AltText      string    `json:"altText"`
	VideoAssetID int64     `json:"videoAssetId"`
	VideoTitle   string    `json:"videoTitle"`
	VideoPageURL string    `json:"videoPageUrl"`
}

// Song is one song that players hear in a game, in the order that Roblox
// ranks it on the game page. ImageURL is the album art, and is empty when
// Roblox has not rendered it.
type Song struct {
	AssetID         int64  `json:"assetId"`
	Title           string `json:"title"`
	Artist          string `json:"artist"`
	DurationSeconds int64  `json:"durationSeconds"`
	ImageURL        string `json:"imageUrl"`
}

// RecommendedGame is a game that Roblox recommends to the players of another
// game, with the counts that a game tile shows.
type RecommendedGame struct {
	Place     Place `json:"place"`
	Playing   int64 `json:"playing"`
	UpVotes   int64 `json:"upVotes"`
	DownVotes int64 `json:"downVotes"`
}

// Event is a time-limited occasion that a game announces on Roblox, such as
// an update or a festival. Roblox writes its ID as a string, because the ID is
// larger than JavaScript numbers hold exactly. GoingCount is nil when the
// app did not read it, and ImageURL is empty when Roblox has not rendered the
// image.
type Event struct {
	EventID     string `json:"eventId"`
	Title       string `json:"title"`
	Subtitle    string `json:"subtitle"`
	Description string `json:"description"`
	// Host is the user or the group that runs the event, or nil when Roblox
	// names neither.
	Host       *EventHost `json:"host"`
	StartsAtMs int64      `json:"startsAtMs"`
	EndsAtMs   int64      `json:"endsAtMs"`
	GoingCount *int64     `json:"goingCount"`
	ImageURL   string     `json:"imageUrl"`
	// Game is the game of the event, which the events of a group name. It is
	// nil for the events of a game and when Roblox does not list the game.
	Game *Place `json:"game"`
	// ImageID is the asset of the event image, which the backend renders.
	ImageID int64 `json:"-"`
	// UniverseID is the game of the event, which the backend names.
	UniverseID int64 `json:"-"`
}

// EventHost is the user or the group that runs an event. Type is "User" or
// "Group".
type EventHost struct {
	ID               int64  `json:"id"`
	Type             string `json:"type"`
	Name             string `json:"name"`
	HasVerifiedBadge bool   `json:"hasVerifiedBadge"`
}

// CreatorStats sums the public games of a user or a group. HasMoreGames
// reports that the creator has more public games than the app counts, so the
// sums are a lower bound.
type CreatorStats struct {
	GameCount    int   `json:"gameCount"`
	HasMoreGames bool  `json:"hasMoreGames"`
	Visits       int64 `json:"visits"`
	Playing      int64 `json:"playing"`
}

// JoinOutcome is how Roblox's join service expects a join to end for an
// account. It is only a prediction: the app never stops a launch because of it.
type JoinOutcome string

const (
	JoinOutcomeJoinable JoinOutcome = "joinable"
	// JoinOutcomeWaiting is a full server, a queue, or a server that Roblox is
	// still starting, where a join can succeed a moment later.
	JoinOutcomeWaiting JoinOutcome = "waiting"
	// JoinOutcomeRestricted is a join that Roblox refuses for the account,
	// such as a creator ban, a private server, or parental controls.
	JoinOutcomeRestricted JoinOutcome = "restricted"
	JoinOutcomeUnknown    JoinOutcome = "unknown"
)

// JoinCheck is Roblox's answer to a join before the client connects. Bans and
// kicks that a game's own scripts apply cannot show here. Message explains a
// restricted outcome in a sentence, and is empty for the other outcomes.
type JoinCheck struct {
	Outcome JoinOutcome `json:"outcome"`
	Message string      `json:"message"`
}

// UserJoinability is whether a user's profile offers to join them, as the
// Roblox website shows it to the account.
type UserJoinability string

const (
	UserJoinable           UserJoinability = "joinable"
	UserNotJoinable        UserJoinability = "notJoinable"
	UserJoinabilityUnknown UserJoinability = "unknown"
)

type PlaceVersions struct {
	Saved     int64 `json:"saved"`
	Published int64 `json:"published"`
}

type SearchQuery struct {
	Text      string `json:"text"`
	SessionID string `json:"sessionId"`
	PageToken string `json:"pageToken"`
}

type SearchPage struct {
	Places        []Place `json:"places"`
	SessionID     string  `json:"sessionId"`
	NextPageToken string  `json:"nextPageToken"`
}

type ServerOrder string

const (
	ServerOrderRecommended ServerOrder = "Recommended"
	ServerOrderBestPing    ServerOrder = "BestLatency"
	ServerOrderMostPlayers ServerOrder = "OccupancyDesc"
	ServerOrderFewest      ServerOrder = "OccupancyAsc"
)

type ServerQuery struct {
	PlaceID     int64       `json:"placeId"`
	Cursor      string      `json:"cursor"`
	Order       ServerOrder `json:"order"`
	ExcludeFull bool        `json:"excludeFull"`
	Limit       int         `json:"limit"`
}

type ServerPage struct {
	Servers        []Server `json:"servers"`
	NextCursor     string   `json:"nextCursor"`
	PreviousCursor string   `json:"previousCursor"`
}

// PingSignal is Roblox's rating of a server's reported ping. Roblox calls it
// pingSignalLevel and sends it only to a signed-in account.
type PingSignal string

const (
	PingSignalLow     PingSignal = "Low"
	PingSignalMedium  PingSignal = "Medium"
	PingSignalHigh    PingSignal = "High"
	PingSignalUnknown PingSignal = ""
)

type Server struct {
	ServerID        string             `json:"serverId"`
	Playing         int64              `json:"playing"`
	MaxPlayers      int64              `json:"maxPlayers"`
	FPS             float64            `json:"fps"`
	PingMs          *int64             `json:"pingMs"`
	PingSignal      PingSignal         `json:"pingSignal"`
	LanguageMatches *int64             `json:"languageMatches"`
	Friends         *int64             `json:"friends"`
	PlayerImages    []string           `json:"playerImages"`
	Record          *ServerRecord      `json:"record"`
	Observation     *ServerObservation `json:"observation"`
}

// ServerObservation sums up the times that this app listed a server. The
// player change is the net change between the first and the last listing, not
// a count of joins and leaves.
type ServerObservation struct {
	FirstSeenMs    int64          `json:"firstSeenMs"`
	LastSeenMs     int64          `json:"lastSeenMs"`
	ListingCount   int            `json:"listingCount"`
	PlayingChange  int64          `json:"playingChange"`
	PlayingHistory []int64        `json:"playingHistory"`
	FPS            ObservedRange  `json:"fps"`
	PingMs         *ObservedRange `json:"pingMs"`
}

type ObservedRange struct {
	Minimum           float64 `json:"minimum"`
	Average           float64 `json:"average"`
	Maximum           float64 `json:"maximum"`
	StandardDeviation float64 `json:"standardDeviation"`
}

// ServerConnection is how the Roblox client reaches a server.
type ServerConnection string

const (
	// ServerConnectionRelay goes through Roblox's UDP relays, which Roblox
	// calls UDMUX.
	ServerConnectionRelay   ServerConnection = "relay"
	ServerConnectionDirect  ServerConnection = "direct"
	ServerConnectionUnknown ServerConnection = ""
)

// ServerDetails is what Roblox's join service tells an account about a
// server, without the tickets and tokens of the join script. A full or closed
// server has no join script, so only the join check and the queue position
// are known.
type ServerDetails struct {
	ServerID            string           `json:"serverId"`
	Join                JoinCheck        `json:"join"`
	QueuePosition       int64            `json:"queuePosition"`
	HasJoinScript       bool             `json:"hasJoinScript"`
	DatacenterID        int64            `json:"datacenterId"`
	Datacenter          *Datacenter      `json:"datacenter"`
	StartedMs           int64            `json:"startedMs"`
	PlaceVersion        int64            `json:"placeVersion"`
	EngineVersion       string           `json:"engineVersion"`
	ReleaseChannel      string           `json:"releaseChannel"`
	Locale              string           `json:"locale"`
	Connection          ServerConnection `json:"connection"`
	Address             string           `json:"address"`
	PingIntervalSeconds int64            `json:"pingIntervalSeconds"`
	// Record is RoValra's record of the server, added when the join service
	// does not place it, such as for a full server.
	Record *ServerRecord `json:"record"`
}

// Datacenter is where RoValra places a Roblox datacenter.
type Datacenter struct {
	City        string `json:"city"`
	Region      string `json:"region"`
	Country     string `json:"country"`
	CountryCode string `json:"countryCode"`
}

type ServerRecord struct {
	ServerID     string `json:"serverId"`
	PlaceVersion int64  `json:"placeVersion"`
	FirstSeenMs  int64  `json:"firstSeenMs"`
	City         string `json:"city"`
	Region       string `json:"region"`
	Country      string `json:"country"`
	CountryCode  string `json:"countryCode"`
	DatacenterID int64  `json:"datacenterId"`
	Address      string `json:"address"`
}

type RecordOrder string

const (
	RecordOrderNewest RecordOrder = "newest"
	RecordOrderOldest RecordOrder = "oldest"
)

type RecordQuery struct {
	PlaceID int64       `json:"placeId"`
	Region  string      `json:"region"`
	Order   RecordOrder `json:"order"`
	Cursor  int64       `json:"cursor"`
	Limit   int         `json:"limit"`
}

type RecordPage struct {
	Servers    []ServerRecord `json:"servers"`
	NextCursor int64          `json:"nextCursor"`
}

type ServerRegion struct {
	Code        string   `json:"code"`
	CountryCode string   `json:"countryCode"`
	Cities      []string `json:"cities"`
	Servers     int64    `json:"servers"`
}

type ServerStats struct {
	Regions       []ServerRegion `json:"regions"`
	NewestVersion int64          `json:"newestVersion"`
	TotalServers  int64          `json:"totalServers"`
}

type Region struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	Country     string `json:"country"`
	CountryCode string `json:"countryCode"`
}

type NearbyRegion struct {
	Region             Region  `json:"region"`
	DistanceKilometers float64 `json:"distanceKilometers"`
}

type RegionServerQuery struct {
	PlaceID           int64    `json:"placeId"`
	Region            string   `json:"region"`
	ExcludedServerIDs []string `json:"excludedServerIds"`
}

type PrivateServerQuery struct {
	PlaceID   int64  `json:"placeId"`
	AccountID int64  `json:"accountId"`
	Cursor    string `json:"cursor"`
}

type PrivateServerPage struct {
	Servers    []PrivateServer `json:"servers"`
	NextCursor string          `json:"nextCursor"`
}

type PrivateServer struct {
	PrivateServerID  int64  `json:"privateServerId"`
	Name             string `json:"name"`
	OwnerID          int64  `json:"ownerId"`
	OwnerName        string `json:"ownerName"`
	OwnerDisplayName string `json:"ownerDisplayName"`
	Owned            bool   `json:"owned"`
	Playing          int64  `json:"playing"`
	MaxPlayers       int64  `json:"maxPlayers"`
	Running          bool   `json:"running"`
	LaunchLink       string `json:"launchLink"`
}

type OwnedPrivateServerPage struct {
	Servers    []OwnedPrivateServer `json:"servers"`
	NextCursor string               `json:"nextCursor"`
}

type OwnedPrivateServer struct {
	PrivateServerID int64  `json:"privateServerId"`
	Name            string `json:"name"`
	Active          bool   `json:"active"`
	UniverseID      int64  `json:"universeId"`
	PlaceID         int64  `json:"placeId"`
	GameName        string `json:"gameName"`
	Price           int64  `json:"price"`
	Renews          bool   `json:"renews"`
	ExpiresAtMs     int64  `json:"expiresAtMs"`
}

type PrivateServerSettings struct {
	PrivateServerID int64               `json:"privateServerId"`
	Name            string              `json:"name"`
	GameName        string              `json:"gameName"`
	Active          bool                `json:"active"`
	FriendsAllowed  bool                `json:"friendsAllowed"`
	Renews          bool                `json:"renews"`
	Expired         bool                `json:"expired"`
	ExpiresAtMs     int64               `json:"expiresAtMs"`
	Price           int64               `json:"price"`
	JoinLink        string              `json:"joinLink"`
	Users           []PrivateServerUser `json:"users"`
}

type PrivateServerUser struct {
	UserID      int64  `json:"userId"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	ImageURL    string `json:"imageUrl"`
}

type PrivateServerOption string

const (
	PrivateServerActive         PrivateServerOption = "active"
	PrivateServerFriendsAllowed PrivateServerOption = "friendsAllowed"
	PrivateServerRenews         PrivateServerOption = "renews"
)

type SavedPrivateServer struct {
	ID          int64  `json:"id"`
	PlaceID     int64  `json:"placeId"`
	Name        string `json:"name"`
	AccessCode  string `json:"accessCode"`
	LinkCode    string `json:"linkCode"`
	LaunchLink  string `json:"launchLink"`
	CreatedAtMs int64  `json:"createdAtMs"`
}

type ListedPrivateServerPage struct {
	Servers []ListedPrivateServer `json:"servers"`
}

type ListedPrivateServer struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	URL  string `json:"url"`
}

// Badge is a badge of a universe. Roblox owns badges per universe, so every
// place of the universe shares them.
type Badge struct {
	BadgeID     int64  `json:"badgeId"`
	Name        string `json:"name"`
	Description string `json:"description"`
	IconURL     string `json:"iconUrl"`
	Enabled     bool   `json:"enabled"`
	// IsModerated reports that Roblox moderated the badge, whose icon it blocks.
	IsModerated        bool    `json:"isModerated"`
	AwardedCount       int64   `json:"awardedCount"`
	AwardedPastDay     int64   `json:"awardedPastDay"`
	PastDayWinFraction float64 `json:"pastDayWinFraction"`
	CreatedAtMs        int64   `json:"createdAtMs"`
}

type BadgeAwardQuery struct {
	AccountID int64   `json:"accountId"`
	BadgeIDs  []int64 `json:"badgeIds"`
}

type BadgeAward struct {
	BadgeID     int64 `json:"badgeId"`
	AwardedAtMs int64 `json:"awardedAtMs"`
}

// GamePass belongs to a universe and is shared by its places.
type GamePass struct {
	GamePassID   int64  `json:"gamePassId"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	IconURL      string `json:"iconUrl"`
	IsForSale    bool   `json:"isForSale"`
	PriceInRobux int64  `json:"priceInRobux"`
	// RegularPriceInRobux is the price before a sale, or nil when the pass
	// is not on sale.
	RegularPriceInRobux *int64 `json:"regularPriceInRobux"`
	IsOwned             bool   `json:"isOwned"`
	// IsModerated reports that Roblox moderated the pass, whose icon it blocks.
	IsModerated bool  `json:"isModerated"`
	CreatedAtMs int64 `json:"createdAtMs"`
	UpdatedAtMs int64 `json:"updatedAtMs"`
}

// DeveloperProduct belongs to a universe and is bought inside the game, as
// many times as the game allows, so no account owns it.
type DeveloperProduct struct {
	DeveloperProductID int64  `json:"developerProductId"`
	Name               string `json:"name"`
	Description        string `json:"description"`
	IconURL            string `json:"iconUrl"`
	IsForSale          bool   `json:"isForSale"`
	PriceInRobux       int64  `json:"priceInRobux"`
}

// FriendsInGame are the account's friends who play a universe, as far as
// their privacy settings show it to the account.
type FriendsInGame struct {
	// Places lists the root place first, then the subplaces that friends play,
	// most friends first.
	Places []FriendPlace `json:"places"`
	// FriendsInHiddenPlaces play the universe, but their privacy settings hide
	// which place and server they are in.
	FriendsInHiddenPlaces []FriendInServer `json:"friendsInHiddenPlaces"`
}

type FriendPlace struct {
	PlaceID     int64          `json:"placeId"`
	Name        string         `json:"name"`
	IsRootPlace bool           `json:"isRootPlace"`
	Servers     []FriendServer `json:"servers"`
	// FriendsInHiddenServers play the place, but their privacy settings hide
	// their server from the account, so the account cannot join them.
	FriendsInHiddenServers []FriendInServer `json:"friendsInHiddenServers"`
}

type FriendServer struct {
	ServerID string           `json:"serverId"`
	Friends  []FriendInServer `json:"friends"`
}

type FriendInServer struct {
	UserID      int64  `json:"userId"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	ImageURL    string `json:"imageUrl"`
}

func PrivateServerLaunchLink(placeID int64, accessCode, linkCode string) string {
	if linkCode != "" {
		link := url.URL{Scheme: "https", Host: "www.roblox.com", Path: "/games/" + strconv.FormatInt(placeID, 10)}
		link.RawQuery = url.Values{"privateServerLinkCode": {linkCode}}.Encode()
		return link.String()
	}
	// Roblox calls a game an experience.
	return "roblox://experiences/start?placeId=" + strconv.FormatInt(placeID, 10) + "&accessCode=" + url.QueryEscape(accessCode)
}

const javaScriptMaxSafeInteger = 1<<53 - 1

func ValidID(id int64) bool {
	return id > 0 && id <= javaScriptMaxSafeInteger
}

func ValidServerID(serverID string) bool {
	// Canonical UUID: 36 characters with dashes at 8, 13, 18, and 23.
	if len(serverID) != 36 {
		return false
	}
	for index, character := range serverID {
		if index == 8 || index == 13 || index == 18 || index == 23 {
			if character != '-' {
				return false
			}
		} else if !strings.ContainsRune("0123456789abcdefABCDEF", character) {
			return false
		}
	}
	return true
}
