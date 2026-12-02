package appservice

import (
	"context"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/sleaze5/RobloxAccountManager/internal/accounts"
	"github.com/sleaze5/RobloxAccountManager/internal/roblox"
	robloxservices "github.com/sleaze5/RobloxAccountManager/internal/roblox/services"
)

type AccountSuspension struct {
	IsWarning  bool  `json:"isWarning"`
	BeginsAtMs int64 `json:"beginsAtMs"`
	EndsAtMs   int64 `json:"endsAtMs"`
}

type AccountRestriction struct {
	Name     string `json:"name"`
	EndsAtMs int64  `json:"endsAtMs"`
}

type AccountStanding struct {
	Level        accounts.StandingLevel `json:"level"`
	Description  string                 `json:"description"`
	Suspension   *AccountSuspension     `json:"suspension"`
	Restrictions []AccountRestriction   `json:"restrictions"`
}

type AccountViolationEvidence struct {
	Label string `json:"label"`
	Text  string `json:"text"`
	AtMs  int64  `json:"atMs"`
}

type AccountViolationAppeal struct {
	State       robloxservices.AppealState `json:"state"`
	CreatedAtMs int64                      `json:"createdAtMs"`
}

type AccountViolation struct {
	ID                 string                          `json:"id"`
	Subject            robloxservices.ViolationSubject `json:"subject"`
	SubjectName        string                          `json:"subjectName"`
	State              robloxservices.ViolationState   `json:"state"`
	CreatedAtMs        int64                           `json:"createdAtMs"`
	Rules              []string                        `json:"rules"`
	Note               string                          `json:"note"`
	Evidence           []AccountViolationEvidence      `json:"evidence"`
	Appeals            []AccountViolationAppeal        `json:"appeals"`
	AppealByMs         int64                           `json:"appealByMs"`
	AppealAttemptsLeft int                             `json:"appealAttemptsLeft"`
	CanAppealInApp     bool                            `json:"canAppealInApp"`
}

type AccountViolationPage struct {
	Violations    []AccountViolation `json:"violations"`
	NextPageToken string             `json:"nextPageToken"`
}

func (service *Service) GetAccountStanding(ctx context.Context, accountID int64) (AccountStanding, error) {
	ctx, version, done, err := service.beginAccountSession(ctx, accountID, "account-standing")
	if err != nil {
		return AccountStanding{}, err
	}
	defer done()
	account, err := service.accountRepository.GetView(ctx, accountID)
	if err != nil {
		return AccountStanding{}, mapRepositoryError(err)
	}
	standing, err := service.readAccountStanding(ctx, accountID, version, account.RobloxUserID)
	if err != nil {
		service.logger.WarnContext(ctx, "account standing unavailable", "operation", "account-standing", "account_id", accountID, "error", err)
		return AccountStanding{}, err
	}
	view := AccountStanding{Level: standing.Level, Description: standing.Description, Restrictions: make([]AccountRestriction, 0, len(standing.Restrictions))}
	if suspension := standing.Suspension; suspension != nil {
		view.Suspension = &AccountSuspension{IsWarning: suspension.IsWarning, BeginsAtMs: unixMillisecondsOrZero(suspension.BeginsAt), EndsAtMs: unixMillisecondsOrZero(suspension.EndsAt)}
	}
	for _, restriction := range standing.Restrictions {
		view.Restrictions = append(view.Restrictions, AccountRestriction{Name: restriction.Name, EndsAtMs: unixMillisecondsOrZero(restriction.EndsAt)})
	}
	return view, nil
}

func (service *Service) GetAccountViolations(ctx context.Context, accountID int64, pageToken string) (AccountViolationPage, error) {
	if len(pageToken) > 4096 {
		return AccountViolationPage{}, &roblox.Error{Kind: roblox.KindProtocol, Endpoint: "account-violations", Message: "This page has expired. Refresh the violations."}
	}
	ctx, version, done, err := service.beginAccountSession(ctx, accountID, "account-violations")
	if err != nil {
		return AccountViolationPage{}, err
	}
	defer done()
	account, err := service.accountRepository.GetView(ctx, accountID)
	if err != nil {
		return AccountViolationPage{}, mapRepositoryError(err)
	}
	listedViolations, nextPageToken, err := service.users.Violations(ctx, accountID, version, account.RobloxUserID, pageToken)
	if err != nil {
		service.logger.WarnContext(ctx, "account violations unavailable", "operation", "account-violations", "account_id", accountID, "error", err)
		return AccountViolationPage{}, err
	}
	page := AccountViolationPage{Violations: make([]AccountViolation, 0, len(listedViolations)), NextPageToken: nextPageToken}
	for _, listedViolation := range listedViolations {
		page.Violations = append(page.Violations, accountViolation(listedViolation))
	}
	return page, nil
}

func accountViolation(listedViolation robloxservices.Violation) AccountViolation {
	violation := AccountViolation{
		ID: listedViolation.ID, Subject: listedViolation.Subject, SubjectName: listedViolation.SubjectName, State: listedViolation.State,
		CreatedAtMs: unixMillisecondsOrZero(listedViolation.CreatedAt), Rules: listedViolation.Rules, Note: listedViolation.Note,
		Evidence: make([]AccountViolationEvidence, 0, len(listedViolation.Evidence)), Appeals: make([]AccountViolationAppeal, 0, len(listedViolation.Appeals)),
		AppealByMs: unixMillisecondsOrZero(listedViolation.AppealBy), AppealAttemptsLeft: listedViolation.AppealAttemptsLeft, CanAppealInApp: listedViolation.CanAppealInApp,
	}
	for _, evidence := range listedViolation.Evidence {
		violation.Evidence = append(violation.Evidence, AccountViolationEvidence{Label: evidence.Label, Text: evidence.Text, AtMs: unixMillisecondsOrZero(evidence.At)})
	}
	for _, appeal := range listedViolation.Appeals {
		violation.Appeals = append(violation.Appeals, AccountViolationAppeal{State: appeal.State, CreatedAtMs: unixMillisecondsOrZero(appeal.CreatedAt)})
	}
	return violation
}

// maxAppealMessageLength is the limit of the appeal form of the Roblox Safety
// dashboard.
const maxAppealMessageLength = 1000

// AppealAccountViolation sends an appeal of a violation. Roblox takes an
// appeal that needs an ID check only on its website.
func (service *Service) AppealAccountViolation(ctx context.Context, accountID int64, violationID, message string) error {
	message = strings.TrimSpace(message)
	if !isRobloxViolationID(violationID) {
		return &roblox.Error{Kind: roblox.KindProtocol, Endpoint: "violation-appeal", Message: "Refresh the violations, then try again."}
	}
	if utf8.RuneCountInString(message) > maxAppealMessageLength {
		return &roblox.Error{Kind: roblox.KindProtocol, Endpoint: "violation-appeal", Message: fmt.Sprintf("Shorten the message to %d characters.", maxAppealMessageLength)}
	}
	ctx, version, done, err := service.beginAccountSession(ctx, accountID, "violation-appeal")
	if err != nil {
		return err
	}
	defer done()
	account, err := service.accountRepository.GetView(ctx, accountID)
	if err != nil {
		return mapRepositoryError(err)
	}
	canAppeal, err := service.users.CanAppealWithoutIDCheck(ctx, accountID, version, account.RobloxUserID, violationID)
	if err != nil {
		service.logger.WarnContext(ctx, "could not check the appeal eligibility", "operation", "violation-appeal", "account_id", accountID, "error", err)
		return err
	}
	if !canAppeal {
		return &roblox.Error{Kind: roblox.KindForbidden, Endpoint: "violation-appeal", Message: "Roblox asks for an ID check before this appeal. Appeal on the Roblox Safety dashboard."}
	}
	if err := service.users.AppealViolation(ctx, accountID, version, account.RobloxUserID, violationID, message); err != nil {
		service.logger.WarnContext(ctx, "could not send the violation appeal", "operation", "violation-appeal", "account_id", accountID, "error", err)
		return err
	}
	service.logger.InfoContext(ctx, "violation appeal sent", "operation", "violation-appeal", "account_id", accountID)
	return nil
}

// isRobloxViolationID accepts the IDs that Roblox gives violations, so that an
// ID cannot change the path of the appeal request.
func isRobloxViolationID(violationID string) bool {
	if violationID == "" || len(violationID) > 128 {
		return false
	}
	for _, character := range violationID {
		if !unicode.IsLetter(character) && !unicode.IsDigit(character) && character != '-' && character != '_' {
			return false
		}
	}
	return true
}

// readAccountStanding reads the account standing, and refreshes the account
// list when the level changed, so that the list warns about the account.
func (service *Service) readAccountStanding(ctx context.Context, accountID, version, userID int64) (robloxservices.AccountStanding, error) {
	previous, _ := service.users.CachedAccountStanding(ctx, userID)
	standing, err := service.users.AccountStanding(ctx, accountID, version, userID)
	if err != nil {
		return robloxservices.AccountStanding{}, err
	}
	if standing.Level == previous {
		return standing, nil
	}
	view, err := service.accountRepository.GetView(ctx, accountID)
	if err != nil {
		if ctx.Err() == nil {
			service.logger.Warn("account standing shows in the account list after the next refresh", "operation", "account-standing-record", "account_id", accountID, "error", err)
		}
		return standing, nil
	}
	service.attachModeration(ctx, &view)
	service.attachVoiceSuspension(ctx, &view)
	service.attachAccountStanding(ctx, &view)
	service.events.send("account:updated", view)
	return standing, nil
}

// attachAccountStanding adds the cached account standing to the view of an
// active or moderated account, and refreshes a standing that is missing or no
// longer fresh in the background.
func (service *Service) attachAccountStanding(ctx context.Context, view *accounts.AccountView) {
	if view.State != accounts.StateActive && view.State != accounts.StateModerated {
		return
	}
	level, fresh := service.users.CachedAccountStanding(ctx, view.RobloxUserID)
	view.Standing = level
	if !fresh {
		service.refreshAccountStanding(view.ID, view.RobloxUserID)
	}
}

func (service *Service) refreshAccountStanding(accountID, userID int64) {
	service.refreshMetadata(fmt.Sprintf("account-standing-%d", userID), func(parent context.Context) {
		ctx, version, done, err := service.beginAccountSession(parent, accountID, "account-standing-refresh")
		if err != nil {
			return
		}
		defer done()
		if _, err := service.readAccountStanding(ctx, accountID, version, userID); err != nil && ctx.Err() == nil {
			service.logger.WarnContext(ctx, "could not refresh the account standing", "operation", "account-standing-refresh", "account_id", accountID, "error", err)
		}
	})
}
