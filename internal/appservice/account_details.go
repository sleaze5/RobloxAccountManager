package appservice

import (
	"context"
	"fmt"
	"time"

	"github.com/sleaze5/RobloxAccountManager/internal/logging"
	"github.com/sleaze5/RobloxAccountManager/internal/roblox"
	robloxservices "github.com/sleaze5/RobloxAccountManager/internal/roblox/services"
)

// AccountDetailsSection names one part of the account info. The frontend reads
// each part on its own so that it shows every part as soon as it arrives.
type AccountDetailsSection string

const (
	DetailsSectionEmail         AccountDetailsSection = "email"
	DetailsSectionPhone         AccountDetailsSection = "phone"
	DetailsSectionGender        AccountDetailsSection = "gender"
	DetailsSectionBirthdate     AccountDetailsSection = "birthdate"
	DetailsSectionAge           AccountDetailsSection = "age"
	DetailsSectionFirstAccount  AccountDetailsSection = "firstAccount"
	DetailsSectionLocale        AccountDetailsSection = "locale"
	DetailsSectionLocation      AccountDetailsSection = "location"
	DetailsSectionPin           AccountDetailsSection = "pin"
	DetailsSectionVoiceChat     AccountDetailsSection = "voiceChat"
	DetailsSectionTwoStep       AccountDetailsSection = "twoStep"
	DetailsSectionRecoveryCodes AccountDetailsSection = "recoveryCodes"
	DetailsSectionPasskeys      AccountDetailsSection = "passkeys"
)

// AccountDetailsSnapshot holds the fields of the one section that was read. It
// is never persisted or logged.
type AccountDetailsSnapshot struct {
	AccountID        int64                 `json:"accountId"`
	Section          AccountDetailsSection `json:"section"`
	IsComplete       bool                  `json:"isComplete"`
	Email            string                `json:"email"`
	EmailVerified    *bool                 `json:"emailVerified"`
	Phone            string                `json:"phone"`
	PhoneVerified    *bool                 `json:"phoneVerified"`
	Gender           string                `json:"gender"`
	Birthdate        string                `json:"birthdate"`
	AgeGroup         string                `json:"ageGroup"`
	AgeVerification  AgeVerification       `json:"ageVerification"`
	FirstAccount     *bool                 `json:"firstAccount"`
	Language         string                `json:"language"`
	AutoTranslations *bool                 `json:"autoTranslations"`
	Location         string                `json:"location"`
	Pin              PinState              `json:"pin"`
	VoiceChat        *VoiceChat            `json:"voiceChat"`
	TwoStepMethods   []string              `json:"twoStepMethods"`
	// RecoveryCodeCount counts the unused recovery codes.
	RecoveryCodeCount        *int64   `json:"recoveryCodeCount"`
	RecoveryCodesCreatedAtMs int64    `json:"recoveryCodesCreatedAtMs"`
	PasskeyNames             []string `json:"passkeyNames"`
}

func (service *Service) GetAccountInfo(ctx context.Context, accountID int64, section AccountDetailsSection) (AccountDetailsSnapshot, error) {
	return readAcrossRotation(ctx, service, accountID, func() (AccountDetailsSnapshot, error) {
		return service.readAccountInfo(ctx, accountID, section)
	})
}

func (service *Service) readAccountInfo(ctx context.Context, accountID int64, section AccountDetailsSection) (AccountDetailsSnapshot, error) {
	ctx, version, done, err := service.beginAccountSession(ctx, accountID, "account-info")
	if err != nil {
		return AccountDetailsSnapshot{}, err
	}
	defer done()
	account, err := service.accountRepository.GetView(ctx, accountID)
	if err != nil {
		return AccountDetailsSnapshot{}, mapRepositoryError(err)
	}
	ctx = logging.StartOperation(ctx, "account-info")
	logger := service.logger.With("operation", "account-info-read", "section", section)
	started := time.Now()
	snapshot := AccountDetailsSnapshot{AccountID: accountID, Section: section}
	var age accountAge
	reads := service.accountDetailsSectionReads(ctx, accountID, version, account.RobloxUserID, section, &snapshot, &age)
	if len(reads) == 0 {
		return AccountDetailsSnapshot{}, &roblox.Error{Kind: roblox.KindProtocol, Endpoint: "account-info", Message: "This account details section does not exist."}
	}
	unavailable, err := service.runAccountReads(ctx, accountID, version, "account-info", logger, reads)
	if err != nil {
		return AccountDetailsSnapshot{}, err
	}
	snapshot.IsComplete = len(unavailable) == 0
	if section == DetailsSectionAge {
		snapshot.AgeGroup, snapshot.AgeVerification = age.group, age.verification()
	}
	logger.DebugContext(ctx, "account details section read finished", "duration_ms", time.Since(started).Milliseconds(), "failed_reads", len(unavailable))
	return snapshot, nil
}

func (service *Service) accountDetailsSectionReads(ctx context.Context, accountID, version, userID int64, section AccountDetailsSection, snapshot *AccountDetailsSnapshot, age *accountAge) []accountRead {
	users := service.users
	readsBySection := map[AccountDetailsSection]func() []accountRead{
		DetailsSectionEmail: func() []accountRead {
			return []accountRead{applyRead("email", func() (robloxservices.UserEmail, error) { return users.Email(ctx, accountID, version) }, func(email robloxservices.UserEmail) {
				snapshot.Email, snapshot.EmailVerified = email.Address, &email.Verified
			})}
		},
		DetailsSectionPhone: func() []accountRead {
			return []accountRead{applyRead("phone", func() (robloxservices.UserPhone, error) { return users.Phone(ctx, accountID, version) }, func(phone robloxservices.UserPhone) {
				snapshot.Phone, snapshot.PhoneVerified = phone.Number, &phone.Verified
			})}
		},
		DetailsSectionGender: func() []accountRead {
			return []accountRead{applyRead("gender", func() (string, error) { return users.Gender(ctx, accountID, version) }, func(gender string) { snapshot.Gender = gender })}
		},
		DetailsSectionBirthdate: func() []accountRead {
			return []accountRead{applyRead("birthdate", func() (robloxservices.UserBirthdate, error) { return users.Birthdate(ctx, accountID, version) }, func(date robloxservices.UserBirthdate) {
				snapshot.Birthdate = fmt.Sprintf("%04d-%02d-%02d", date.Year, date.Month, date.Day)
			})}
		},
		DetailsSectionAge: func() []accountRead { return service.ageReads(ctx, accountID, version, age) },
		DetailsSectionFirstAccount: func() []accountRead {
			return []accountRead{applyRead("firstAccount", func() (bool, error) { return users.FirstAccount(ctx, accountID, version, userID) }, func(first bool) { snapshot.FirstAccount = &first })}
		},
		DetailsSectionLocale: func() []accountRead {
			return []accountRead{applyRead("locale", func() (robloxservices.UserLocale, error) { return users.Locale(ctx, accountID, version) }, func(locale robloxservices.UserLocale) {
				snapshot.Language, snapshot.AutoTranslations = locale.Language, locale.AutoTranslations
			})}
		},
		DetailsSectionLocation: func() []accountRead {
			return []accountRead{applyRead("location", func() (string, error) { return users.AccountLocation(ctx, accountID, version) }, func(location string) { snapshot.Location = location })}
		},
		DetailsSectionPin: func() []accountRead {
			return []accountRead{applyRead("pin", func() (robloxservices.AccountPin, error) { return users.Pin(ctx, accountID, version) }, func(pin robloxservices.AccountPin) { snapshot.Pin = pinState(pin) })}
		},
		DetailsSectionVoiceChat: func() []accountRead {
			return []accountRead{service.voiceChatRead(ctx, accountID, version, userID, &snapshot.VoiceChat)}
		},
		DetailsSectionTwoStep: func() []accountRead {
			return []accountRead{applyRead("twoStep", func() ([]robloxservices.UserVerificationMethod, error) {
				return users.TwoStepVerification(ctx, accountID, version, userID)
			}, func(methods []robloxservices.UserVerificationMethod) {
				snapshot.TwoStepMethods = enabledVerificationMethods(methods)
			})}
		},
		DetailsSectionRecoveryCodes: func() []accountRead {
			return []accountRead{applyRead("recoveryCodes", func() (robloxservices.UserRecoveryCodes, error) {
				return users.RecoveryCodes(ctx, accountID, version, userID)
			}, func(codes robloxservices.UserRecoveryCodes) {
				snapshot.RecoveryCodeCount = &codes.ActiveCount
				if !codes.CreatedAt.IsZero() {
					snapshot.RecoveryCodesCreatedAtMs = codes.CreatedAt.UnixMilli()
				}
			})}
		},
		DetailsSectionPasskeys: func() []accountRead {
			return []accountRead{applyRead("passkeys", func() ([]string, error) { return users.Passkeys(ctx, accountID, version) }, func(names []string) { snapshot.PasskeyNames = names })}
		},
	}
	sectionReads, ok := readsBySection[section]
	if !ok {
		return nil
	}
	return sectionReads()
}
