package services

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/sleaze5/RobloxAccountManager/internal/roblox"
)

const (
	maxGroupAnnouncementTitleLength   = 200
	maxGroupAnnouncementContentLength = 4000
)

// GroupAnnouncement is the post that a group pins to the top of its page,
// which replaced the shout on the Roblox website. ImageURL is empty when the
// post has no image or Roblox has not rendered it.
type GroupAnnouncement struct {
	Title        string `json:"title"`
	Content      string `json:"content"`
	ImageURL     string `json:"imageUrl"`
	ImageAssetID int64  `json:"-"`
	// LikeCount is nil when the group hides its reaction counts.
	LikeCount  *int64 `json:"likeCount"`
	PostedAtMs int64  `json:"postedAtMs"`
}

// GroupAnnouncement reads the announcement of the group. It is nil when the
// group has none, which Roblox answers with no content. Verified on
// 2026-12-11.
func (service *Users) GroupAnnouncement(ctx context.Context, accountID, version, groupID int64) (*GroupAnnouncement, error) {
	const endpoint = "group-announcement"
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	address := &url.URL{Scheme: "https", Host: "apis.roblox.com", Path: "/community-links/v1/groups/" + strconv.FormatInt(groupID, 10) + "/shout"}
	response, err := service.client.Do(ctx, roblox.Request{
		Endpoint: endpoint, AccountID: accountID, ExpectedSecretVersion: version,
		Authenticated: true, Method: http.MethodGet, URL: address, MaxResponseSize: 64 << 10,
		Retry: roblox.RetryPolicy{MaxAttempts: 2, Idempotent: true, RetryServerErrors: true, RetryRateLimit: true},
	})
	if err != nil {
		return nil, err
	}
	if response.Status == http.StatusNoContent || len(bytes.TrimSpace(response.Body)) == 0 {
		return nil, nil
	}
	var payload struct {
		Title                    string `json:"title"`
		Content                  string `json:"content"`
		ImageAssetID             int64  `json:"imageAssetId"`
		LikeCount                int64  `json:"likeCount"`
		AreReactionCountsVisible bool   `json:"areReactionCountsVisible"`
		CreatedAt                string `json:"createdAt"`
	}
	if err := json.Unmarshal(response.Body, &payload); err != nil {
		return nil, &roblox.Error{Kind: roblox.KindProtocol, Endpoint: endpoint, Status: response.Status, Message: "Could not load the group. Try again later.", Cause: err}
	}
	announcement := &GroupAnnouncement{
		Title:        boundedText(payload.Title, maxGroupAnnouncementTitleLength),
		Content:      boundedText(payload.Content, maxGroupAnnouncementContentLength),
		ImageAssetID: max(payload.ImageAssetID, 0),
		PostedAtMs:   robloxTimeMs(payload.CreatedAt),
	}
	if strings.TrimSpace(announcement.Title) == "" && strings.TrimSpace(announcement.Content) == "" {
		return nil, nil
	}
	if payload.AreReactionCountsVisible {
		likeCount := max(payload.LikeCount, 0)
		announcement.LikeCount = &likeCount
	}
	return announcement, nil
}
