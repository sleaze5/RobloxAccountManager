package appservice

import (
	"context"
	"strconv"
	"strings"

	"github.com/sleaze5/RobloxAccountManager/internal/roblox"
)

type AccountCopyField string

const (
	CopyDisplayName AccountCopyField = "display-name"
	CopyUsername    AccountCopyField = "username"
	CopyUserID      AccountCopyField = "user-id"
	CopyCookie      AccountCopyField = "cookie"
)

func (service *Service) CopyAccountFields(ctx context.Context, accountIDs []int64, field AccountCopyField, copyText func(string) bool) error {
	fieldValues := make([]string, 0, len(accountIDs))
	sessions := make([]roblox.SessionSnapshot, 0, len(accountIDs))
	for _, accountID := range accountIDs {
		if field == CopyCookie {
			session, err := service.sessions.Snapshot(accountID)
			if err != nil {
				return mapRepositoryError(err)
			}
			sessions = append(sessions, session)
			fieldValues = append(fieldValues, session.Cookie)
			continue
		}
		fieldValue, err := service.accountFieldValue(ctx, accountID, field)
		if err != nil {
			return err
		}
		fieldValues = append(fieldValues, fieldValue)
	}
	for _, accountID := range accountIDs {
		if err := service.checkClipboardAccount(ctx, accountID); err != nil {
			return err
		}
	}
	for _, session := range sessions {
		if session.Context.Err() != nil || !service.sessions.VersionCurrent(session.AccountID, session.SecretVersion) {
			return clipboardError("An account changed. Try again.")
		}
	}
	if !copyText(strings.Join(fieldValues, "\n")) {
		service.logger.Warn("could not copy the account field", "operation", "account-copy", "account_count", len(accountIDs), "field", field)
		return clipboardError("Could not copy the account details. Try again.")
	}
	return nil
}

func (service *Service) accountFieldValue(ctx context.Context, accountID int64, field AccountCopyField) (string, error) {
	view, err := service.accountRepository.GetView(ctx, accountID)
	if err != nil {
		return "", mapRepositoryError(err)
	}
	var fieldText string
	switch field {
	case CopyDisplayName:
		fieldText = view.DisplayName
		if fieldText == "" {
			fieldText = view.Username
		}
	case CopyUsername:
		fieldText = view.Username
	case CopyUserID:
		fieldText = strconv.FormatInt(view.RobloxUserID, 10)
	default:
		return "", clipboardError("The requested account field is invalid.")
	}
	return fieldText, nil
}

func (service *Service) checkClipboardAccount(ctx context.Context, accountID int64) error {
	if ctx.Err() != nil || !service.vault.Unlocked() {
		return clipboardError("The copy was canceled or the vault is locked. Unlock the vault and try again.")
	}
	_, err := service.accountRepository.GetView(ctx, accountID)
	return mapRepositoryError(err)
}

func clipboardError(message string) error {
	return &roblox.Error{Kind: roblox.KindProtocol, Endpoint: "account-clipboard", Message: message}
}
