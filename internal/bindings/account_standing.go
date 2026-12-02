package bindings

import (
	"context"

	"github.com/sleaze5/RobloxAccountManager/internal/appservice"
)

func (service *Service) GetAccountStanding(ctx context.Context, accountID int64) (appservice.AccountStanding, error) {
	if err := positiveID(accountID, "account-standing"); err != nil {
		return appservice.AccountStanding{}, err
	}
	return service.core.GetAccountStanding(ctx, accountID)
}

func (service *Service) GetAccountViolations(ctx context.Context, accountID int64, pageToken string) (appservice.AccountViolationPage, error) {
	if err := positiveID(accountID, "account-violations"); err != nil {
		return appservice.AccountViolationPage{}, err
	}
	return service.core.GetAccountViolations(ctx, accountID, pageToken)
}

func (service *Service) AppealAccountViolation(ctx context.Context, accountID int64, violationID, message string) error {
	if err := positiveID(accountID, "violation-appeal"); err != nil {
		return err
	}
	return service.core.AppealAccountViolation(ctx, accountID, violationID, message)
}
