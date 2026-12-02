package services

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/sleaze5/RobloxAccountManager/internal/accounts"
	"github.com/sleaze5/RobloxAccountManager/internal/roblox"
)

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
	if err := service.readStanding(ctx, accountID, version, "account-standing", "https://usermoderation.roblox.com/v1/account-standing", 64<<10, &payload); err != nil {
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

type AppealState string

const (
	AppealInReview AppealState = "inReview"
	AppealAccepted AppealState = "accepted"
	AppealDenied   AppealState = "denied"
	// AppealClosed is an appeal that Roblox closed without a decision, which
	// Roblox calls an educational pass.
	AppealClosed AppealState = "closed"
)

var appealStateByRobloxState = map[string]AppealState{
	"APPEAL_STATE_REQUESTED":        AppealInReview,
	"APPEAL_STATE_ACCEPTED":         AppealAccepted,
	"APPEAL_STATE_DENIED":           AppealDenied,
	"APPEAL_STATE_EDUCATIONAL_PASS": AppealClosed,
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
	ID string
	// Subject is the kind of content, and SubjectName the Roblox name of a
	// kind that the app does not know, such as Place ID.
	Subject     ViolationSubject
	SubjectName string
	State       ViolationState
	CreatedAt   time.Time
	// Rules are the names of the rules that the violation broke.
	Rules    []string
	Note     string
	Evidence []ViolationEvidence
	Appeals  []ViolationAppeal
	// AppealBy is the last time to appeal, and zero when Roblox takes no
	// appeal for the violation.
	AppealBy           time.Time
	AppealAttemptsLeft int
	// CanAppealInApp is false for a violation without content, which Roblox
	// appeals only through its support site.
	CanAppealInApp bool
}

// ViolationEvidence is one fact that Roblox reviewed, such as the text of a
// chat message or a Place ID. Text or At holds the value.
type ViolationEvidence struct {
	Label string
	Text  string
	At    time.Time
}

type ViolationAppeal struct {
	State     AppealState
	CreatedAt time.Time
}

type robloxViolationContent struct {
	ContentType string `json:"content_type"`
	AssetType   string `json:"asset_type"`
}

type robloxEvidenceElement struct {
	Type     string   `json:"type"`
	LabelKey string   `json:"labelKey"`
	Text     *string  `json:"text"`
	Unix     *float64 `json:"unix"`
}

type robloxViolationEvidence struct {
	Type        string `json:"type"`
	DisplayMeta *struct {
		CapitalizedKey string `json:"capitalized_key"`
	} `json:"display_meta"`
	Elements []robloxEvidenceElement `json:"elements"`
}

type robloxViolation struct {
	UID                     string                   `json:"uid"`
	State                   string                   `json:"state"`
	CreateTime              string                   `json:"create_time"`
	AppealByTime            string                   `json:"appeal_by_time"`
	RemainingAppealAttempts int                      `json:"remaining_appeal_attempts"`
	UserNote                string                   `json:"user_note"`
	AbuseTypeKeys           map[string]string        `json:"abuse_type_keys"`
	AllowedAppealTypes      []string                 `json:"allowed_appeal_types"`
	Content                 *robloxViolationContent  `json:"content"`
	Evidence                *robloxViolationEvidence `json:"evidence"`
	Appeals                 []struct {
		State      string `json:"state"`
		CreateTime string `json:"create_time"`
	} `json:"appeals"`
}

// hasPlatformEvidence reports evidence that Roblox can show, which the
// dashboard treats like content.
func (evidence *robloxViolationEvidence) hasPlatformEvidence() bool {
	return evidence != nil && evidence.Type == "platform" && evidence.DisplayMeta != nil && evidence.DisplayMeta.CapitalizedKey != ""
}

func violationSubject(content *robloxViolationContent, evidence *robloxViolationEvidence) (ViolationSubject, string) {
	if evidence.hasPlatformEvidence() {
		evidenceType := strings.TrimPrefix(evidence.DisplayMeta.CapitalizedKey, "Label.Type.")
		if subject, known := violationSubjectByEvidenceType[evidenceType]; known {
			return subject, ""
		}
		return ViolationContent, robloxKeyName(evidence.DisplayMeta.CapitalizedKey)
	}
	if content == nil {
		return ViolationBehavior, ""
	}
	if content.ContentType == "CONTENT_TYPE_ASSET" {
		if subject, known := violationSubjectByAssetType[content.AssetType]; known {
			return subject, ""
		}
		return ViolationContent, ""
	}
	if subject, known := violationSubjectByContentType[content.ContentType]; known {
		return subject, ""
	}
	return ViolationContent, ""
}

// robloxKeyName turns a Roblox translation key into its English name, such
// as Label.PlaceId into Place ID, because the app has no Roblox translations.
func robloxKeyName(key string) string {
	key = key[strings.LastIndex(key, ".")+1:]
	words := []string{}
	start := 0
	for index, character := range key {
		if index > start && unicode.IsUpper(character) {
			words = append(words, key[start:index])
			start = index
		}
	}
	words = append(words, key[start:])
	for index, word := range words {
		switch {
		case word == "Id":
			words[index] = "ID"
		case index > 0:
			words[index] = strings.ToLower(word)
		}
	}
	return strings.TrimSpace(strings.Join(words, " "))
}

// ruleName turns a Roblox violation type, such as VIOLATION_TYPE_HATE_SPEECH,
// into a rule name, such as Hate speech. The Safety dashboard shows the same
// key when it has no translation.
func ruleName(violationType string) string {
	name := strings.ReplaceAll(strings.ToLower(strings.TrimPrefix(violationType, "VIOLATION_TYPE_")), "_", " ")
	if name == "" {
		return ""
	}
	return strings.ToUpper(name[:1]) + name[1:]
}

func violationEvidence(evidence *robloxViolationEvidence) []ViolationEvidence {
	if !evidence.hasPlatformEvidence() {
		return nil
	}
	facts := []ViolationEvidence{}
	for _, element := range evidence.Elements {
		fact := ViolationEvidence{Label: robloxKeyName(element.LabelKey)}
		switch {
		case element.Type == "text" && element.Text != nil:
			fact.Text = strings.TrimSpace(*element.Text)
		case element.Type == "timestamp" && element.Unix != nil && *element.Unix > 0:
			fact.At = time.Unix(int64(*element.Unix), 0).UTC()
		default:
			continue
		}
		if fact.Label != "" && (fact.Text != "" || !fact.At.IsZero()) {
			facts = append(facts, fact)
		}
	}
	return facts
}

func violationRules(abuseTypeKeys map[string]string) []string {
	rules := []string{}
	for violationType := range abuseTypeKeys {
		if violationType != "VIOLATION_TYPE_NONE" && violationType != "VIOLATION_TYPE_INVALID" {
			rules = append(rules, ruleName(violationType))
		}
	}
	slices.Sort(rules)
	return rules
}

func violationAppeals(listedViolation robloxViolation) []ViolationAppeal {
	appeals := make([]ViolationAppeal, 0, len(listedViolation.Appeals))
	for _, listedAppeal := range listedViolation.Appeals {
		appeal := ViolationAppeal{State: appealStateByRobloxState[listedAppeal.State]}
		if appeal.State == "" {
			appeal.State = AppealInReview
		}
		if createdAt, err := time.Parse(time.RFC3339, listedAppeal.CreateTime); err == nil {
			appeal.CreatedAt = createdAt.UTC()
		}
		appeals = append(appeals, appeal)
	}
	return appeals
}

func decodeViolation(listedViolation robloxViolation, now time.Time) Violation {
	state, known := violationStateByRobloxState[listedViolation.State]
	if !known {
		state = ViolationActive
	}
	subject, subjectName := violationSubject(listedViolation.Content, listedViolation.Evidence)
	violation := Violation{
		ID: listedViolation.UID, Subject: subject, SubjectName: subjectName, State: state,
		Note: strings.TrimSpace(listedViolation.UserNote), Evidence: violationEvidence(listedViolation.Evidence),
		AppealAttemptsLeft: max(0, listedViolation.RemainingAppealAttempts),
	}
	if createdAt, err := time.Parse(time.RFC3339, listedViolation.CreateTime); err == nil {
		violation.CreatedAt = createdAt.UTC()
	}
	violation.Rules = violationRules(listedViolation.AbuseTypeKeys)
	violation.Appeals = violationAppeals(listedViolation)
	// The dashboard offers an appeal only with attempts left, before the
	// appeal deadline, and for an active or denied violation. Roblox calls an
	// ordinary appeal the appeal type "appeal".
	appealBy, err := time.Parse(time.RFC3339, listedViolation.AppealByTime)
	if err == nil && appealBy.After(now) && violation.AppealAttemptsLeft > 0 && (state == ViolationActive || state == ViolationAppealDenied) {
		violation.AppealBy = appealBy.UTC()
		hasContent := listedViolation.Content != nil || listedViolation.Evidence.hasPlatformEvidence()
		violation.CanAppealInApp = hasContent && slices.Contains(listedViolation.AllowedAppealTypes, "appeal")
	}
	return violation
}

// Violations reads one page of the rule violations of the account, newest
// first. Shape verified against the Safety dashboard bundle and a signed-in
// response on 2026-12-02.
func (service *Users) Violations(ctx context.Context, accountID, version, userID int64, pageToken string) ([]Violation, string, error) {
	var payload struct {
		Violations    *[]robloxViolation `json:"violations"`
		NextPageToken string             `json:"next_page_token"`
	}
	query := url.Values{"page_size": {strconv.Itoa(violationPageSize)}}
	if pageToken != "" {
		query.Set("page_token", pageToken)
	}
	address := "https://apis.roblox.com/moderation-appeal-service/v1/users/" + strconv.FormatInt(userID, 10) + "/violations?" + query.Encode()
	if err := service.readStanding(ctx, accountID, version, "account-violations", address, 1<<20, &payload); err != nil {
		return nil, "", err
	}
	if payload.Violations == nil || len(*payload.Violations) > violationPageSize || len(payload.NextPageToken) > maxCursorLength {
		return nil, "", invalidAccountStanding("account-violations")
	}
	now := time.Now()
	violations := make([]Violation, 0, len(*payload.Violations))
	for _, listedViolation := range *payload.Violations {
		violations = append(violations, decodeViolation(listedViolation, now))
	}
	return violations, payload.NextPageToken, nil
}

func violationAddress(userID int64, violationID string) string {
	return "https://apis.roblox.com/moderation-appeal-service/v2/users/" + strconv.FormatInt(userID, 10) + "/violations/" + url.PathEscape(violationID)
}

// CanAppealWithoutIDCheck reports whether Roblox takes an appeal of the
// violation now. Roblox answers false when the appeal needs an ID check,
// which only its website can run.
func (service *Users) CanAppealWithoutIDCheck(ctx context.Context, accountID, version, userID int64, violationID string) (bool, error) {
	var payload struct {
		IsEligible *bool `json:"isEligible"`
	}
	if err := service.readStanding(ctx, accountID, version, "violation-appeal-eligibility", violationAddress(userID, violationID)+"/appeal-eligibility", 64<<10, &payload); err != nil {
		return false, err
	}
	if payload.IsEligible == nil {
		return false, invalidAccountStanding("violation-appeal-eligibility")
	}
	return *payload.IsEligible, nil
}

// AppealViolation sends an appeal of the violation with the message of the
// user, which may be empty. Shape from the Safety dashboard bundle on
// 2026-12-02.
func (service *Users) AppealViolation(ctx context.Context, accountID, version, userID int64, violationID, message string) error {
	type appeal struct {
		Violation  string `json:"violation"`
		Message    string `json:"message"`
		AppealType string `json:"appeal_type"`
	}
	body, err := json.Marshal(struct {
		Appeal appeal `json:"appeal"`
	}{Appeal: appeal{
		Violation: "users/" + strconv.FormatInt(userID, 10) + "/violations/" + violationID,
		Message:   message, AppealType: "appeal",
	}})
	if err != nil {
		return fmt.Errorf("encode the violation appeal: %w", err)
	}
	endpoint, _ := url.Parse("https://apis.roblox.com/moderation-appeal-service/v2/users/" + strconv.FormatInt(userID, 10) + "/appeals")
	_, err = service.client.Do(ctx, roblox.Request{
		Endpoint: "violation-appeal", AccountID: accountID, ExpectedSecretVersion: version,
		Authenticated: true, CanUseModeratedSession: true, Method: http.MethodPost, URL: endpoint,
		Body: body, ContentType: "application/json", RequiresCSRF: true, MaxResponseSize: 64 << 10,
	})
	return err
}

// readStanding reads a Safety dashboard response. A banned account can read
// it, as on the Roblox website.
func (service *Users) readStanding(ctx context.Context, accountID, version int64, endpoint, address string, maxResponseSizeBytes int64, target any) error {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	endpointURL, _ := url.Parse(address)
	response, err := service.client.Do(ctx, roblox.Request{
		Endpoint: endpoint, AccountID: accountID, ExpectedSecretVersion: version,
		Authenticated: true, CanUseModeratedSession: true, Method: http.MethodGet, URL: endpointURL,
		ContentType: "application/json", MaxResponseSize: maxResponseSizeBytes,
		Retry: roblox.RetryPolicy{MaxAttempts: 2, RetryServerErrors: true, RetryRateLimit: true},
	})
	if err != nil {
		return err
	}
	if err := json.Unmarshal(response.Body, target); err != nil {
		return invalidAccountStanding(endpoint)
	}
	return nil
}

func invalidAccountStanding(endpoint string) error {
	return &roblox.Error{Kind: roblox.KindProtocol, Endpoint: endpoint, Message: "Could not load the account standing. Try again later."}
}
