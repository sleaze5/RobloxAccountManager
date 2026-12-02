package appservice

import (
	"context"
	"fmt"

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

type AccountViolation struct {
	ID          string                          `json:"id"`
	Subject     robloxservices.ViolationSubject `json:"subject"`
	State       robloxservices.ViolationState   `json:"state"`
	CreatedAtMs int64                           `json:"createdAtMs"`
	AppealByMs  int64                           `json:"appealByMs"`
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
		page.Violations = append(page.Violations, AccountViolation{
			ID: listedViolation.ID, Subject: listedViolation.Subject, State: listedViolation.State,
			CreatedAtMs: unixMillisecondsOrZero(listedViolation.CreatedAt), AppealByMs: unixMillisecondsOrZero(listedViolation.AppealBy),
		})
	}
	return page, nil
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
// account whose cookie works, and refreshes a status that is missing or no
// longer fresh in the background.
func (service *Service) attachAccountStanding(ctx context.Context, view *accounts.AccountView) {
	if view.State != accounts.StateActive {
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
