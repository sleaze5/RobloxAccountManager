package services

import (
	"context"
	"encoding/json"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/sleaze5/RobloxAccountManager/internal/accounts"
	"github.com/sleaze5/RobloxAccountManager/internal/roblox"
)

// The violations response holds evidence, so a small page stays below the
// response size limit.
const violationPageSize = 10

// Roblox calls the account standing the account status. These are its values.
var standingLevelByRobloxStatus = map[string]accounts.StandingLevel{
	"all_good": accounts.StandingAllGood,
	"fair":     accounts.StandingFair,
	"at_risk":  accounts.StandingAtRisk,
	"critical": accounts.StandingCritical,
	"banned":   accounts.StandingBanned,
}

type AccountStanding struct {
	Level        accounts.StandingLevel
	Description  string
	Suspension   *AccountSuspension
	Restrictions []AccountRestriction
}

// AccountSuspension is the worst running Roblox punishment of the account. A
// warning has no end.
type AccountSuspension struct {
	IsWarning bool
	BeginsAt  time.Time
	EndsAt    time.Time
}

// AccountRestriction is a Roblox feature that the account cannot use until
// EndsAt, such as chat in games. Name is the feature name that Roblox writes.
type AccountRestriction struct {
	Name   string
	EndsAt time.Time
}

type robloxIntervention struct {
	Type      string `json:"type"`
	StartTime string `json:"startTime"`
	// Roblox gives the duration in nanoseconds, as a number or a string.
	Duration *json.Number `json:"duration"`
}

// endsAt returns the end of the intervention, or a zero time when Roblox
// gave no duration.
func (intervention robloxIntervention) endsAt() (time.Time, time.Time) {
	beginsAt, err := time.Parse(time.RFC3339, intervention.StartTime)
	if err != nil || intervention.Duration == nil {
		return beginsAt, time.Time{}
	}
	durationNanoseconds, err := intervention.Duration.Int64()
	if err != nil || durationNanoseconds <= 0 {
		return beginsAt, time.Time{}
	}
	return beginsAt, beginsAt.Add(time.Duration(durationNanoseconds))
}

// AccountStanding reads the account standing that the Roblox Safety dashboard
// shows. Shape verified against the dashboard bundle and a signed-in response
// on 2026-12-02.
func (service *Users) AccountStanding(ctx context.Context, accountID, version, userID int64) (AccountStanding, error) {
	var payload struct {
		StatusInfo *struct {
			Status            string `json:"status"`
			StatusDescription string `json:"statusDescription"`
		} `json:"statusInfo"`
		Features []struct {
			LabelName    string              `json:"labelName"`
			Intervention *robloxIntervention `json:"intervention"`
		} `json:"features"`
		WorstPlatformIntervention *robloxIntervention `json:"worstPlatformIntervention"`
	}
	if err := service.readAccountDetails(ctx, accountID, version, "account-standing", "https://usermoderation.roblox.com/v1/account-standing", &payload); err != nil {
		return AccountStanding{}, err
	}
	if payload.StatusInfo == nil {
		return AccountStanding{}, invalidAccountStanding("account-standing")
	}
	level, known := standingLevelByRobloxStatus[payload.StatusInfo.Status]
	if !known {
		return AccountStanding{}, invalidAccountStanding("account-standing")
	}
	now := time.Now()
	standing := AccountStanding{Level: level, Description: strings.TrimSpace(payload.StatusInfo.StatusDescription)}
	// Roblox shows the worst intervention only when it is a warning or a
	// suspension that has not ended. Delete is a termination, which the
	// moderation of the account already shows.
	if intervention := payload.WorstPlatformIntervention; intervention != nil && intervention.Type != "Delete" {
		beginsAt, endsAt := intervention.endsAt()
		if endsAt.IsZero() || endsAt.After(now) {
			standing.Suspension = &AccountSuspension{IsWarning: intervention.Type == "Warn", BeginsAt: beginsAt, EndsAt: endsAt}
		}
	}
	for _, feature := range payload.Features {
		if feature.Intervention == nil {
			continue
		}
		_, endsAt := feature.Intervention.endsAt()
		if !endsAt.IsZero() && !endsAt.After(now) {
			continue
		}
		standing.Restrictions = append(standing.Restrictions, AccountRestriction{Name: strings.TrimSpace(feature.LabelName), EndsAt: endsAt})
	}
	service.cache.SaveAccountStanding(ctx, userID, level)
	return standing, nil
}

// CachedAccountStanding returns the last account standing read for a user, or
// an empty level, and whether it is fresh.
func (service *Users) CachedAccountStanding(ctx context.Context, userID int64) (accounts.StandingLevel, bool) {
	return service.cache.AccountStanding(ctx, userID)
}

type ViolationState string

const (
	ViolationActive         ViolationState = "active"
	ViolationAppealing      ViolationState = "appealing"
	ViolationAppealAccepted ViolationState = "appealAccepted"
	ViolationAppealDenied   ViolationState = "appealDenied"
	ViolationInactive       ViolationState = "inactive"
)

var violationStateByRobloxState = map[string]ViolationState{
	"VIOLATION_STATE_INITIATED":        ViolationActive,
	"VIOLATION_STATE_APPEAL_ACTIVE":    ViolationAppealing,
	"VIOLATION_STATE_APPEAL_ACCEPTED":  ViolationAppealAccepted,
	"VIOLATION_STATE_APPEAL_DENIED":    ViolationAppealDenied,
	"VIOLATION_STATE_INACTIVE":         ViolationInactive,
	"VIOLATION_STATE_EDUCATIONAL_PASS": ViolationInactive,
}

// ViolationSubject names what broke the rules, such as a chat message or an
// avatar. ViolationBehavior is a violation without content.
type ViolationSubject string

const (
	ViolationBehavior  ViolationSubject = "behavior"
	ViolationChat      ViolationSubject = "chat"
	ViolationVoice     ViolationSubject = "voice"
	ViolationAvatar    ViolationSubject = "avatar"
	ViolationProfile   ViolationSubject = "profile"
	ViolationLook      ViolationSubject = "look"
	ViolationBundle    ViolationSubject = "bundle"
	ViolationAudio     ViolationSubject = "audio"
	ViolationImage     ViolationSubject = "image"
	ViolationVideo     ViolationSubject = "video"
	ViolationModel     ViolationSubject = "model"
	ViolationMesh      ViolationSubject = "mesh"
	ViolationPlugin    ViolationSubject = "plugin"
	ViolationAccessory ViolationSubject = "accessory"
	ViolationGame      ViolationSubject = "game"
	ViolationContent   ViolationSubject = "content"
)

// Roblox content types of a violation. Roblox calls a game an experience.
var violationSubjectByContentType = map[string]ViolationSubject{
	"CONTENT_TYPE_BUNDLE":       ViolationBundle,
	"CONTENT_TYPE_AVATAR":       ViolationAvatar,
	"CONTENT_TYPE_USER_PROFILE": ViolationProfile,
	"CONTENT_TYPE_LOOK":         ViolationLook,
	"CONTENT_TYPE_CHAT":         ViolationChat,
}

var violationSubjectByAssetType = map[string]ViolationSubject{
	"ASSET_TYPE_AUDIO":        ViolationAudio,
	"ASSET_TYPE_IMAGE":        ViolationImage,
	"ASSET_TYPE_MODEL":        ViolationModel,
	"ASSET_TYPE_EXPERIENCE":   ViolationGame,
	"ASSET_TYPE_3D_ACCESSORY": ViolationAccessory,
	"ASSET_TYPE_MESH":         ViolationMesh,
	"ASSET_TYPE_PLUGIN":       ViolationPlugin,
}

// Platform evidence names its type with a Roblox translation key, such as
// Label.Type.ChatMessage.
var violationSubjectByEvidenceType = map[string]ViolationSubject{
	"ChatMessage":    ViolationChat,
	"Text":           ViolationChat,
	"VoiceChat":      ViolationVoice,
	"InGameBehavior": ViolationBehavior,
	"UserProfile":    ViolationProfile,
	"Avatar":         ViolationAvatar,
	"Looks":          ViolationLook,
	"Bundle":         ViolationBundle,
	"Audio":          ViolationAudio,
	"Image":          ViolationImage,
	"Decal":          ViolationImage,
	"Video":          ViolationVideo,
	"Model":          ViolationModel,
	"Mesh":           ViolationMesh,
	"Plugin":         ViolationPlugin,
	"Game":           ViolationGame,
}

type Violation struct {
	ID        string
	Subject   ViolationSubject
	State     ViolationState
	CreatedAt time.Time
	// AppealBy is the last time to appeal, and zero when Roblox takes no
	// appeal for the violation.
	AppealBy time.Time
}

type robloxViolationContent struct {
	ContentType string `json:"content_type"`
	AssetType   string `json:"asset_type"`
}

type robloxViolationEvidence struct {
	Type        string `json:"type"`
	DisplayMeta *struct {
		CapitalizedKey string `json:"capitalized_key"`
	} `json:"display_meta"`
}

func violationSubject(content *robloxViolationContent, evidence *robloxViolationEvidence) ViolationSubject {
	if evidence != nil && evidence.Type == "platform" && evidence.DisplayMeta != nil {
		evidenceType := strings.TrimPrefix(evidence.DisplayMeta.CapitalizedKey, "Label.Type.")
		if subject, known := violationSubjectByEvidenceType[evidenceType]; known {
			return subject
		}
		return ViolationContent
	}
	if content == nil {
		return ViolationBehavior
	}
	if content.ContentType == "CONTENT_TYPE_ASSET" {
		if subject, known := violationSubjectByAssetType[content.AssetType]; known {
			return subject
		}
		return ViolationContent
	}
	if subject, known := violationSubjectByContentType[content.ContentType]; known {
		return subject
	}
	return ViolationContent
}

// Violations reads one page of the rule violations of the account, newest
// first. Shape verified against the Safety dashboard bundle and a signed-in
// response on 2026-12-02.
func (service *Users) Violations(ctx context.Context, accountID, version, userID int64, pageToken string) ([]Violation, string, error) {
	var payload struct {
		Violations *[]struct {
			UID                     string                   `json:"uid"`
			State                   string                   `json:"state"`
			CreateTime              string                   `json:"create_time"`
			AppealByTime            string                   `json:"appeal_by_time"`
			RemainingAppealAttempts int                      `json:"remaining_appeal_attempts"`
			Content                 *robloxViolationContent  `json:"content"`
			Evidence                *robloxViolationEvidence `json:"evidence"`
		} `json:"violations"`
		NextPageToken string `json:"next_page_token"`
	}
	query := url.Values{"page_size": {strconv.Itoa(violationPageSize)}}
	if pageToken != "" {
		query.Set("page_token", pageToken)
	}
	address := "https://apis.roblox.com/moderation-appeal-service/v1/users/" + strconv.FormatInt(userID, 10) + "/violations?" + query.Encode()
	if err := service.readAccountDetails(ctx, accountID, version, "account-violations", address, &payload); err != nil {
		return nil, "", err
	}
	if payload.Violations == nil || len(*payload.Violations) > violationPageSize || len(payload.NextPageToken) > maxCursorLength {
		return nil, "", invalidAccountStanding("account-violations")
	}
	now := time.Now()
	violations := make([]Violation, 0, len(*payload.Violations))
	for _, listedViolation := range *payload.Violations {
		state, known := violationStateByRobloxState[listedViolation.State]
		if !known {
			state = ViolationActive
		}
		violation := Violation{ID: listedViolation.UID, Subject: violationSubject(listedViolation.Content, listedViolation.Evidence), State: state}
		if createdAt, err := time.Parse(time.RFC3339, listedViolation.CreateTime); err == nil {
			violation.CreatedAt = createdAt.UTC()
		}
		// The dashboard offers an appeal only with attempts left, before the
		// appeal deadline, and for an active or denied violation.
		appealBy, err := time.Parse(time.RFC3339, listedViolation.AppealByTime)
		if err == nil && appealBy.After(now) && listedViolation.RemainingAppealAttempts > 0 && (state == ViolationActive || state == ViolationAppealDenied) {
			violation.AppealBy = appealBy.UTC()
		}
		violations = append(violations, violation)
	}
	return violations, payload.NextPageToken, nil
}

func invalidAccountStanding(endpoint string) error {
	return &roblox.Error{Kind: roblox.KindProtocol, Endpoint: endpoint, Message: "Could not load the account standing. Try again later."}
}
