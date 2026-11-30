package appservice

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"sync"
	"time"

	"github.com/sleaze5/RobloxAccountManager/internal/accounts"
)

func secureUint64() uint64 {
	var randomBytes [8]byte
	_, _ = rand.Read(randomBytes[:])
	return binary.LittleEndian.Uint64(randomBytes[:])
}

const (
	staleValidationInterval = 15 * time.Minute
	backgroundWorkers       = 3
)

func (service *Service) startBackground() {
	service.stopBackground()
	service.mutex.Lock()
	ctx, cancel := context.WithCancel(service.lifecycle)
	service.backgroundCancel = cancel
	service.mutex.Unlock()
	service.logger.Debug("background account check started", "worker_count", backgroundWorkers)
	go service.backgroundValidation(ctx)
}

func (service *Service) stopBackground() {
	service.mutex.Lock()
	cancel := service.backgroundCancel
	service.backgroundCancel = nil
	service.mutex.Unlock()
	if cancel != nil {
		cancel()
		service.logger.Debug("background account check stopped")
	}
}

func (service *Service) backgroundValidation(ctx context.Context) {
	jobs := make(chan int64)
	var workers sync.WaitGroup
	for range backgroundWorkers {
		workers.Go(func() {
			service.validateBackgroundJobs(ctx, jobs)
		})
	}
	defer func() {
		close(jobs)
		workers.Wait()
	}()

	timer := time.NewTimer(2 * time.Second)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}

		if !service.events.isBackgroundPaused(time.Now()) {
			if !service.enqueueBackgroundValidation(ctx, jobs) {
				return
			}
		}
		timer.Reset(time.Minute)
	}
}

func (service *Service) validateBackgroundJobs(ctx context.Context, jobs <-chan int64) {
	for {
		select {
		case <-ctx.Done():
			return
		case accountID, ok := <-jobs:
			if !ok {
				return
			}
			if _, err := service.CheckAccount(ctx, accountID); err != nil && ctx.Err() == nil {
				service.logger.Warn("could not check accounts in the background", "account_id", accountID, "error", err)
			}
		}
	}
}

func (service *Service) enqueueBackgroundValidation(ctx context.Context, jobs chan<- int64) bool {
	nowMs := time.Now().UTC().UnixMilli()
	var cursor *accounts.AccountCursor
	for {
		page, err := service.accountRepository.Page(ctx, accounts.AccountQuery{Cursor: cursor})
		if err != nil {
			if ctx.Err() != nil {
				return false
			}
			service.logger.Error("could not refresh the account list in the background", "error", err)
			return true
		}
		for _, view := range page.Accounts {
			if view.State == accounts.StateDisabled || view.State == accounts.StateReauthRequired || view.LastValidatedAtMs != nil && nowMs-*view.LastValidatedAtMs < staleValidationInterval.Milliseconds() {
				continue
			}
			jitter := time.NewTimer(time.Duration(secureUint64()%1500) * time.Millisecond)
			select {
			case <-ctx.Done():
				jitter.Stop()
				return false
			case <-jitter.C:
			}
			select {
			case jobs <- view.ID:
			case <-ctx.Done():
				return false
			}
		}
		if page.NextCursor == nil {
			break
		}
		cursor = page.NextCursor
	}
	return true
}
