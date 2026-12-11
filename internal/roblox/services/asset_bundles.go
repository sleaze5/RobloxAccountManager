package services

import (
	"context"
	"strconv"

	"github.com/sleaze5/RobloxAccountManager/internal/games"
	"github.com/sleaze5/RobloxAccountManager/internal/roblox"
)

const (
	assetBundlesEndpoint = "inventory-asset-bundles"
	// maxAssetBundles bounds the bundles that include one asset. An asset is
	// part of a few bundles at most.
	maxAssetBundles = 10
)

// AssetBundles lists the bundles that include the asset, such as the body
// that includes a torso, as RoValra reads them. Roblox answers an asset that
// no bundle includes with no bundles. Shape from the catalog API. Verified on
// 2026-12-11.
func (service *Users) AssetBundles(ctx context.Context, accountID, version, assetID int64) ([]CategorizedInventoryItem, error) {
	var payload struct {
		Data *[]struct {
			ID          int64  `json:"id"`
			Name        string `json:"name"`
			Description string `json:"description"`
			BundleType  string `json:"bundleType"`
			Creator     struct {
				ID       int64  `json:"id"`
				Name     string `json:"name"`
				Type     string `json:"type"`
				Verified bool   `json:"hasVerifiedBadge"`
			} `json:"creator"`
		} `json:"data"`
	}
	address := "https://catalog.roblox.com/v1/assets/" + strconv.FormatInt(assetID, 10) + "/bundles?limit=" + strconv.Itoa(maxAssetBundles)
	if err := service.readAccountDetails(ctx, accountID, version, assetBundlesEndpoint, address, &payload); err != nil {
		return nil, err
	}
	if payload.Data == nil || len(*payload.Data) > maxAssetBundles {
		return nil, &roblox.Error{Kind: roblox.KindProtocol, Endpoint: assetBundlesEndpoint, Message: "Could not load the bundles. Try again later."}
	}
	bundles := make([]CategorizedInventoryItem, 0, len(*payload.Data))
	for _, listedBundle := range *payload.Data {
		if !games.ValidID(listedBundle.ID) {
			continue
		}
		bundle := InventoryItem{
			ItemID: listedBundle.ID, Name: boundedText(listedBundle.Name, maxInventoryItemNameLength), TypeName: listedBundle.BundleType,
			Description:             boundedText(listedBundle.Description, maxInventoryDescriptionLength),
			CreatorName:             boundedText(listedBundle.Creator.Name, maxInventoryItemNameLength),
			CreatorHasVerifiedBadge: listedBundle.Creator.Verified,
			thumbnailType:           "BundleThumbnail", CatalogItemType: CatalogBundle,
		}
		bundle.setCreator(listedBundle.Creator.ID, listedBundle.Creator.Type)
		bundles = append(bundles, CategorizedInventoryItem{Category: InventoryBundles, Item: bundle})
	}
	return bundles, nil
}
