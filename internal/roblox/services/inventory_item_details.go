package services

import (
	"cmp"
	"context"
	"errors"
	"math"
	"net/http"
	"net/url"
	"slices"
	"strconv"

	"github.com/sleaze5/RobloxAccountManager/internal/roblox"
)

// InventoryItemDetails is what the item dialog shows beyond the inventory
// page. A timestamp is 0 and an ID is empty when Roblox does not list it for
// the kind of item.
type InventoryItemDetails struct {
	// LargeImageURL is empty for an item that Roblox renders only small.
	LargeImageURL        string `json:"largeImageUrl"`
	CreatedAtMs          int64  `json:"createdAtMs"`
	UpdatedAtMs          int64  `json:"updatedAtMs"`
	CollectibleItemID    string `json:"collectibleItemId"`
	CollectibleProductID string `json:"collectibleProductId"`
	AwardingGameName     string `json:"awardingGameName"`
	HasModelView         bool   `json:"hasModelView"`
	HasRenderedModel     bool   `json:"hasRenderedModel"`
	// CanTryOn reports whether an avatar can wear the item, so that a preview
	// can show it on the avatar of the account.
	CanTryOn bool `json:"canTryOn"`
	// CanHaveRelatedItems reports whether the item can include or use other
	// assets, as a bundle or a model file does.
	CanHaveRelatedItems bool `json:"canHaveRelatedItems"`
	CanDownload         bool `json:"canDownload"`
	// CanExplore reports whether the file of the item, or of each asset of a
	// bundle, holds instances that the explorer shows.
	CanExplore bool `json:"canExplore"`
	// Availability tells whether Roblox moderated or deleted the item.
	Availability ItemAvailability `json:"availability"`
	// Resale is nil for an item that is not a collectible, or when its read
	// failed.
	Resale *ItemResale `json:"resale"`
	// Resellers holds the cheapest copies that users sell. It is nil for an
	// item that is not a collectible, or when its read failed.
	Resellers []ItemReseller `json:"resellers"`
}

// ItemReseller is a user who sells a copy of a limited item.
type ItemReseller struct {
	UserView

	ImageURL     string `json:"imageUrl"`
	PriceInRobux int64  `json:"priceInRobux"`
	// SerialNumber is nil for a copy that Roblox did not number.
	SerialNumber *int64 `json:"serialNumber"`
}

type ItemAvailability string

const (
	ItemAvailable ItemAvailability = "available"
	// ItemModerated is an item that Roblox moderated and deleted the content
	// of, whose name and dates remain.
	ItemModerated ItemAvailability = "moderated"
	// ItemDeleted is an asset that Roblox lists nowhere anymore.
	ItemDeleted ItemAvailability = "deleted"
)

// MarkUnavailable removes the actions that need an item's content after Roblox
// moderates or deletes it.
func (details *InventoryItemDetails) MarkUnavailable(availability ItemAvailability) {
	details.Availability = availability
	details.HasModelView = false
	details.HasRenderedModel = false
	details.CanTryOn = false
	details.CanHaveRelatedItems = false
	details.CanDownload = false
	details.CanExplore = false
}

// inventoryItemType is the item type that the inventory ownership API takes.
type inventoryItemType string

const (
	inventoryItemAsset    inventoryItemType = "Asset"
	inventoryItemBundle   inventoryItemType = "Bundle"
	inventoryItemBadge    inventoryItemType = "Badge"
	inventoryItemGamePass inventoryItemType = "GamePass"
)

func inventoryItemTypeOf(category InventoryCategory) (inventoryItemType, bool) {
	switch category {
	case InventoryBadges:
		return inventoryItemBadge, true
	case InventoryGamePasses:
		return inventoryItemGamePass, true
	case InventoryBundles:
		return inventoryItemBundle, true
	case InventoryCollectibles, InventoryOtherAssets:
		return inventoryItemAsset, true
	default:
		_, ok := inventoryAssetTypesByCategory[category]
		return inventoryItemAsset, ok
	}
}

// IsAssetCategory reports whether the category lists assets, whose IDs the
// worn asset list can hold, rather than bundles, badges, or game passes.
func IsAssetCategory(category InventoryCategory) bool {
	itemType, ok := inventoryItemTypeOf(category)
	return ok && itemType == inventoryItemAsset
}

// LargeImageTarget names the large image of an asset or a bundle. Roblox
// renders badges and game passes only small. Verified on 2026-11-14.
func LargeImageTarget(category InventoryCategory, itemID int64) (ThumbnailTarget, bool) {
	itemType, ok := inventoryItemTypeOf(category)
	switch {
	case !ok:
		return ThumbnailTarget{}, false
	case itemType == inventoryItemAsset:
		return ThumbnailTarget{Type: "Asset", TargetID: itemID}, true
	case itemType == inventoryItemBundle:
		return ThumbnailTarget{Type: "BundleThumbnail", TargetID: itemID}, true
	}
	return ThumbnailTarget{}, false
}

// IconTarget names the icon of a badge or a game pass, which Roblox renders
// only small.
func IconTarget(category InventoryCategory, itemID int64) (ThumbnailTarget, bool) {
	switch category {
	case InventoryBadges:
		return ThumbnailTarget{Type: "BadgeIcon", TargetID: itemID}, true
	case InventoryGamePasses:
		return ThumbnailTarget{Type: "GamePass", TargetID: itemID}, true
	default:
		return ThumbnailTarget{}, false
	}
}

// InventoryItemDetails reads the dates and collectible IDs of one item. Each
// kind of item has its own endpoint. Verified against the API on 2026-11-14.
func (service *Users) InventoryItemDetails(ctx context.Context, accountID, version int64, category InventoryCategory, itemID int64) (InventoryItemDetails, error) {
	itemType, ok := inventoryItemTypeOf(category)
	if !ok {
		return InventoryItemDetails{}, &roblox.Error{Kind: roblox.KindProtocol, Endpoint: "inventory-item-details", Message: "Select an inventory category."}
	}
	itemIDText := strconv.FormatInt(itemID, 10)
	var (
		details InventoryItemDetails
		err     error
	)
	switch itemType {
	case inventoryItemBadge:
		details, err = service.badgeItemDetails(ctx, accountID, version, itemIDText)
	case inventoryItemGamePass:
		details, err = service.gamePassItemDetails(ctx, accountID, version, itemIDText)
	case inventoryItemBundle:
		details, err = service.bundleItemDetails(ctx, accountID, version, itemIDText)
	default:
		details, err = service.assetItemDetails(ctx, accountID, version, itemIDText)
	}
	if err != nil {
		return InventoryItemDetails{}, err
	}
	// Only the details of an asset tell that Roblox moderated or deleted it.
	if details.Availability == "" {
		details.Availability = ItemAvailable
	}
	details.HasModelView = hasModelView(category)
	details.HasRenderedModel = hasRenderedModel(category)
	details.CanTryOn = canTryOn(category)
	details.CanHaveRelatedItems = category == InventoryBundles || hasDependencies(category)
	details.CanDownload = canDownload(category)
	details.CanExplore = canExplore(category)
	if details.Availability != ItemAvailable {
		details.MarkUnavailable(details.Availability)
	}
	return details, nil
}

// canTryOn reports whether the items of the category are assets that an
// avatar wears, other than animations, which a still image cannot show.
func canTryOn(category InventoryCategory) bool {
	switch category {
	case InventoryCollectibles, InventoryAccessories, InventoryClassicClothing, InventoryLayeredClothing,
		InventoryHeadsAndBodies, InventoryFaces, InventoryGear:
		return true
	default:
		return false
	}
}

// hasModelView reports whether the 3D viewer shows the items of the category:
// every item that Roblox renders as a model, classic clothing on a plain
// avatar, and animations and emotes played on the avatar of the account.
func hasModelView(category InventoryCategory) bool {
	return hasRenderedModel(category) || category == InventoryClassicClothing ||
		category == InventoryAnimations || category == InventoryEmotes
}

// hasRenderedModel reports whether the model can come from Roblox. For
// bundles, the model comes from the outfit that the bundle lists.
func hasRenderedModel(category InventoryCategory) bool {
	switch category {
	case InventoryCollectibles, InventoryAccessories, InventoryLayeredClothing,
		InventoryHeadsAndBodies, InventoryFaces, InventoryBundles, InventoryGear, InventoryModels:
		return true
	default:
		return false
	}
}

// InventoryItemModelManifestURL reads the address of the 3D model manifest of
// the item, or an empty address while Roblox renders the model.
func (service *Users) InventoryItemModelManifestURL(ctx context.Context, accountID, version int64, category InventoryCategory, itemID int64) (string, error) {
	const endpoint = "inventory-item-model"
	if !hasRenderedModel(category) {
		return "", &roblox.Error{Kind: roblox.KindProtocol, Endpoint: endpoint, Message: "Roblox cannot show this item in 3D."}
	}
	if category != InventoryBundles {
		return service.AssetModelManifestURL(ctx, accountID, version, itemID)
	}
	payload, err := service.readBundleDetails(ctx, accountID, version, endpoint, strconv.FormatInt(itemID, 10))
	if err != nil {
		return "", err
	}
	outfitID, hasOutfit := payload.outfitID()
	if !hasOutfit {
		return "", &roblox.Error{Kind: roblox.KindProtocol, Endpoint: endpoint, Message: "Roblox cannot show this bundle in 3D."}
	}
	return service.renderedModelManifestURL(ctx, accountID, version, endpoint, "https://thumbnails.roblox.com/v1/users/outfit-3d?outfitId="+strconv.FormatInt(outfitID, 10))
}

// assetItemDetails reads the economy details, which Roblox lists for every
// asset, including places, models, and decals.
func (service *Users) assetItemDetails(ctx context.Context, accountID, version int64, assetID string) (InventoryItemDetails, error) {
	var payload struct {
		Created              string `json:"Created"`
		Updated              string `json:"Updated"`
		CollectibleItemID    string `json:"CollectibleItemId"`
		CollectibleProductID string `json:"CollectibleProductId"`
	}
	err := service.readAccountDetails(ctx, accountID, version, "inventory-asset-details", "https://economy.roblox.com/v2/assets/"+assetID+"/details", &payload)
	if remote, isRemote := errors.AsType[*roblox.Error](err); isRemote && (remote.Status == http.StatusBadRequest || remote.Status == http.StatusNotFound) {
		return service.developAssetItemDetails(ctx, accountID, version, assetID, err)
	}
	if err != nil {
		return InventoryItemDetails{}, err
	}
	return InventoryItemDetails{
		CreatedAtMs: robloxTimeMs(payload.Created), UpdatedAtMs: robloxTimeMs(payload.Updated),
		CollectibleItemID:    boundedText(payload.CollectibleItemID, maxInventoryItemNameLength),
		CollectibleProductID: boundedText(payload.CollectibleProductID, maxInventoryItemNameLength),
	}, nil
}

// developAssetItemDetails reads the details of an asset that the economy API
// no longer lists from the develop API, which still lists a hidden or
// moderated asset, as RoSeal reads it. An asset that neither lists is
// deleted. economyError is returned when the develop API fails too.
func (service *Users) developAssetItemDetails(ctx context.Context, accountID, version int64, assetID string, economyError error) (InventoryItemDetails, error) {
	var payload struct {
		Data []struct {
			ID          int64  `json:"id"`
			Created     string `json:"created"`
			Updated     string `json:"updated"`
			IsModerated bool   `json:"isModerated"`
		} `json:"data"`
	}
	if err := service.readAccountDetails(ctx, accountID, version, "inventory-asset-develop-details", "https://develop.roblox.com/v1/assets?assetIds="+assetID, &payload); err != nil {
		return InventoryItemDetails{}, economyError
	}
	for _, listedAsset := range payload.Data {
		if strconv.FormatInt(listedAsset.ID, 10) != assetID {
			continue
		}
		availability := ItemAvailable
		if listedAsset.IsModerated {
			availability = ItemModerated
		}
		return InventoryItemDetails{
			CreatedAtMs: robloxTimeMs(listedAsset.Created), UpdatedAtMs: robloxTimeMs(listedAsset.Updated),
			Availability: availability,
		}, nil
	}
	return InventoryItemDetails{Availability: ItemDeleted}, nil
}

// bundleDetailsPayload is a bundle as the catalog details API lists it. The
// bundled items are assets, and the UserOutfit that shows the bundle.
type bundleDetailsPayload struct {
	ItemCreatedUtc    string `json:"itemCreatedUtc"`
	CollectibleItemID string `json:"collectibleItemId"`
	BundledItems      []struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
		Type string `json:"type"`
	} `json:"bundledItems"`
}

// outfitID finds the UserOutfit that Roblox lists to show the bundle.
func (payload bundleDetailsPayload) outfitID() (int64, bool) {
	for _, bundledItem := range payload.BundledItems {
		if bundledItem.Type == "UserOutfit" && bundledItem.ID > 0 {
			return bundledItem.ID, true
		}
	}
	return 0, false
}

func (service *Users) readBundleDetails(ctx context.Context, accountID, version int64, endpoint, bundleID string) (bundleDetailsPayload, error) {
	var payload bundleDetailsPayload
	err := service.readAccountDetails(ctx, accountID, version, endpoint, "https://catalog.roblox.com/v1/catalog/items/"+bundleID+"/details?itemType=Bundle", &payload)
	return payload, err
}

// bundleItemDetails reads the catalog details of the bundle, which list no
// update time.
func (service *Users) bundleItemDetails(ctx context.Context, accountID, version int64, bundleID string) (InventoryItemDetails, error) {
	payload, err := service.readBundleDetails(ctx, accountID, version, "inventory-bundle-details", bundleID)
	if err != nil {
		return InventoryItemDetails{}, err
	}
	return InventoryItemDetails{
		CreatedAtMs:       robloxTimeMs(payload.ItemCreatedUtc),
		CollectibleItemID: boundedText(payload.CollectibleItemID, maxInventoryItemNameLength),
	}, nil
}

func (service *Users) badgeItemDetails(ctx context.Context, accountID, version int64, badgeID string) (InventoryItemDetails, error) {
	var payload struct {
		Created          string `json:"created"`
		Updated          string `json:"updated"`
		AwardingUniverse struct {
			Name string `json:"name"`
		} `json:"awardingUniverse"`
	}
	if err := service.readAccountDetails(ctx, accountID, version, "inventory-badge-details", "https://badges.roblox.com/v1/badges/"+badgeID, &payload); err != nil {
		return InventoryItemDetails{}, err
	}
	return InventoryItemDetails{
		CreatedAtMs: robloxTimeMs(payload.Created), UpdatedAtMs: robloxTimeMs(payload.Updated),
		AwardingGameName: boundedText(payload.AwardingUniverse.Name, maxInventoryItemNameLength),
	}, nil
}

func (service *Users) gamePassItemDetails(ctx context.Context, accountID, version int64, gamePassID string) (InventoryItemDetails, error) {
	var payload struct {
		Created string `json:"Created"`
		Updated string `json:"Updated"`
	}
	if err := service.readAccountDetails(ctx, accountID, version, "inventory-game-pass-details", "https://apis.roblox.com/game-passes/v1/game-passes/"+gamePassID+"/product-info", &payload); err != nil {
		return InventoryItemDetails{}, err
	}
	return InventoryItemDetails{CreatedAtMs: robloxTimeMs(payload.Created), UpdatedAtMs: robloxTimeMs(payload.Updated)}, nil
}

// IsInventoryItemOwned reads whether the user owns the item. Roblox answers
// a bare true or false. Verified on 2026-11-14.
func (service *Users) IsInventoryItemOwned(ctx context.Context, accountID, version, userID int64, category InventoryCategory, itemID int64) (bool, error) {
	itemType, ok := inventoryItemTypeOf(category)
	if !ok {
		return false, &roblox.Error{Kind: roblox.KindProtocol, Endpoint: "inventory-item-ownership", Message: "Select an inventory category."}
	}
	var isOwned bool
	address := "https://inventory.roblox.com/v1/users/" + strconv.FormatInt(userID, 10) + "/items/" + string(itemType) + "/" + strconv.FormatInt(itemID, 10) + "/is-owned"
	if err := service.readAccountDetails(ctx, accountID, version, "inventory-item-ownership", address, &isOwned); err != nil {
		return false, err
	}
	return isOwned, nil
}

// maxResalePoints keeps a year of the daily resale prices of an item.
const maxResalePoints = 365

// ItemResale is how the copies of a limited item sold between users. Points
// holds one entry for each day with a sale, oldest first.
type ItemResale struct {
	// RecentAveragePrice is nil when Roblox lists none.
	RecentAveragePrice *int64            `json:"recentAveragePrice"`
	Points             []ItemResalePoint `json:"points"`
}

type ItemResalePoint struct {
	DateMs int64 `json:"dateMs"`
	// PriceInRobux is the average price of the sales of the day.
	PriceInRobux int64 `json:"priceInRobux"`
	SaleCount    int64 `json:"saleCount"`
}

// ItemResale reads the resale history of a collectible item from the
// Marketplace sales API, which the item page of the Roblox website reads.
func (service *Users) ItemResale(ctx context.Context, accountID, version int64, collectibleItemID string) (ItemResale, error) {
	const endpoint = "item-resale"
	type dataPoint struct {
		Value float64 `json:"value"`
		Date  string  `json:"date"`
	}
	var payload struct {
		PriceDataPoints    *[]dataPoint `json:"priceDataPoints"`
		VolumeDataPoints   []dataPoint  `json:"volumeDataPoints"`
		RecentAveragePrice *float64     `json:"recentAveragePrice"`
	}
	address := &url.URL{Scheme: "https", Host: "apis.roblox.com", Path: "/marketplace-sales/v1/item/" + url.PathEscape(collectibleItemID) + "/resale-data"}
	if err := service.readLargeAccountDetails(ctx, accountID, version, endpoint, address, &payload, "Could not load the resale prices. Try again later."); err != nil {
		return ItemResale{}, err
	}
	if payload.PriceDataPoints == nil {
		return ItemResale{}, invalidInventory(endpoint)
	}
	resale := ItemResale{Points: []ItemResalePoint{}}
	if payload.RecentAveragePrice != nil && *payload.RecentAveragePrice > 0 {
		price := int64(math.Round(*payload.RecentAveragePrice))
		resale.RecentAveragePrice = &price
	}
	saleCounts := make(map[int64]int64, len(payload.VolumeDataPoints))
	for _, point := range payload.VolumeDataPoints {
		if dateMs := robloxTimeMs(point.Date); dateMs > 0 && point.Value > 0 {
			saleCounts[dateMs] = int64(math.Round(point.Value))
		}
	}
	for _, point := range *payload.PriceDataPoints {
		if dateMs := robloxTimeMs(point.Date); dateMs > 0 && point.Value > 0 {
			resale.Points = append(resale.Points, ItemResalePoint{DateMs: dateMs, PriceInRobux: int64(math.Round(point.Value)), SaleCount: saleCounts[dateMs]})
		}
	}
	slices.SortFunc(resale.Points, func(first, second ItemResalePoint) int { return cmp.Compare(first.DateMs, second.DateMs) })
	if len(resale.Points) > maxResalePoints {
		resale.Points = resale.Points[len(resale.Points)-maxResalePoints:]
	}
	return resale, nil
}

// maxItemResellers is how many of the cheapest copies for resale the item
// dialog shows.
const maxItemResellers = 10

// ItemResellerListing is one copy of a limited item that a user sells.
type ItemResellerListing struct {
	SellerID     int64 `json:"sellerId"`
	PriceInRobux int64 `json:"priceInRobux"`
	// SerialNumber is nil for a copy that Roblox did not number.
	SerialNumber *int64 `json:"serialNumber"`
}

// ItemResellerListings reads the cheapest copies of a collectible item that
// users sell, cheapest first, as the item page of the Roblox website lists
// them. Verified on 2026-12-11.
func (service *Users) ItemResellerListings(ctx context.Context, accountID, version int64, collectibleItemID string) ([]ItemResellerListing, error) {
	const endpoint = "item-resellers"
	var payload struct {
		Data *[]struct {
			Seller struct {
				SellerID   int64  `json:"sellerId"`
				SellerType string `json:"sellerType"`
			} `json:"seller"`
			Price        int64  `json:"price"`
			SerialNumber *int64 `json:"serialNumber"`
		} `json:"data"`
	}
	address := "https://apis.roblox.com/marketplace-sales/v1/item/" + url.PathEscape(collectibleItemID) + "/resellers?limit=" + strconv.Itoa(maxItemResellers)
	if err := service.readAccountDetails(ctx, accountID, version, endpoint, address, &payload); err != nil {
		return nil, err
	}
	if payload.Data == nil {
		return nil, invalidInventory(endpoint)
	}
	listings := make([]ItemResellerListing, 0, len(*payload.Data))
	for _, listedCopy := range *payload.Data {
		// Roblox lists only users as sellers of a copy.
		if listedCopy.Seller.SellerType != "User" || listedCopy.Seller.SellerID <= 0 || listedCopy.Price <= 0 {
			continue
		}
		listings = append(listings, ItemResellerListing{SellerID: listedCopy.Seller.SellerID, PriceInRobux: listedCopy.Price, SerialNumber: listedCopy.SerialNumber})
	}
	return listings[:min(len(listings), maxItemResellers)], nil
}
