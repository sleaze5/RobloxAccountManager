package roblox

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/sleaze5/RobloxAccountManager/internal/accounts"
	"golang.org/x/sync/singleflight"
)

type SessionSnapshot struct {
	AccountID       int64
	SecretVersion   int64
	Cookie          string
	BrowserID       string
	CookieExpiresAt *time.Time
	State           accounts.SessionState
	Context         context.Context
}

type runtimeSession struct {
	mutex           sync.RWMutex
	secretVersion   int64
	csrfToken       string
	browserID       string
	context         context.Context
	cancel          context.CancelFunc
	validationGroup singleflight.Group
}

type credentialLoader func(context.Context, int64) (accounts.SessionRecord, error)

type SessionManager struct {
	mutex          sync.RWMutex
	sessions       map[int64]*runtimeSession
	loader         credentialLoader
	locked         bool
	browserIDs     map[int64]string
	usedBrowserIDs map[string]struct{}
}

func NewSessionManager() *SessionManager {
	return &SessionManager{sessions: make(map[int64]*runtimeSession), locked: true, browserIDs: make(map[int64]string), usedBrowserIDs: make(map[string]struct{})}
}

func (manager *SessionManager) SetLoader(loader func(context.Context, int64) (accounts.SessionRecord, error)) {
	manager.mutex.Lock()
	manager.loader = loader
	manager.mutex.Unlock()
}

func (manager *SessionManager) Unlock() {
	manager.mutex.Lock()
	manager.locked = false
	manager.mutex.Unlock()
}

func (manager *SessionManager) Put(record accounts.SessionRecord, browserID string) error {
	if record.AccountID <= 0 || record.SecretVersion <= 0 {
		return errors.New("load invalid account session")
	}
	manager.mutex.Lock()
	if manager.locked {
		manager.mutex.Unlock()
		return &Error{Kind: KindVaultLocked, Message: "The vault is locked. Unlock it first."}
	}
	old := manager.sessions[record.AccountID]
	manager.sessions[record.AccountID] = newRuntimeSession(record.SecretVersion, manager.browserIDLocked(record.AccountID, browserID))
	manager.mutex.Unlock()
	if old != nil {
		old.close()
	}
	return nil
}

func (manager *SessionManager) ApplyRotation(record accounts.SessionRecord) error {
	session, err := manager.runtime(record.AccountID, record)
	if err != nil {
		return err
	}
	session.mutex.Lock()
	currentVersion := session.secretVersion
	if record.SecretVersion <= currentVersion {
		session.mutex.Unlock()
		if record.SecretVersion < currentVersion {
			return accounts.ErrStaleSecret
		}
		return nil
	}
	oldCancel := session.cancel
	session.context, session.cancel = context.WithCancel(context.Background())
	session.secretVersion = record.SecretVersion
	session.csrfToken = ""
	session.mutex.Unlock()
	oldCancel()
	return nil
}

func (manager *SessionManager) Snapshot(accountID int64) (SessionSnapshot, error) {
	manager.mutex.RLock()
	loader := manager.loader
	locked := manager.locked
	manager.mutex.RUnlock()
	if locked {
		return SessionSnapshot{}, &Error{Kind: KindVaultLocked, Message: "The vault is locked. Unlock it first."}
	}
	if loader == nil {
		return SessionSnapshot{}, &Error{Kind: KindProtocol, Message: "Could not read the account cookie. Try again."}
	}
	record, err := loader(context.Background(), accountID)
	if err != nil {
		return SessionSnapshot{}, &Error{Kind: KindAccountNotFound, Message: "Could not find the account. Refresh to try again.", Cause: err}
	}
	session, err := manager.runtime(accountID, record)
	if err != nil {
		return SessionSnapshot{}, err
	}
	session.mutex.RLock()
	operationContext := session.context
	browserID := session.browserID
	session.mutex.RUnlock()
	return SessionSnapshot{
		AccountID:       accountID,
		SecretVersion:   record.SecretVersion,
		Cookie:          record.Roblosecurity,
		BrowserID:       browserID,
		CookieExpiresAt: copyTime(record.CookieExpiresAt),
		State:           record.State,
		Context:         operationContext,
	}, nil
}

// SessionKey identifies one cookie in one unlocked vault. SQLite can reuse
// an account ID after removal, and each new account starts at version 1.
type SessionKey struct {
	AccountID     int64
	SecretVersion int64
	done          <-chan struct{}
}

func (manager *SessionManager) SessionKey(accountID, version int64) (SessionKey, bool) {
	session := manager.get(accountID)
	if session == nil {
		return SessionKey{}, false
	}
	session.mutex.RLock()
	defer session.mutex.RUnlock()
	if session.secretVersion != version || session.context.Err() != nil {
		return SessionKey{}, false
	}
	return SessionKey{AccountID: accountID, SecretVersion: version, done: session.context.Done()}, true
}

func (manager *SessionManager) VersionCurrent(accountID, version int64) bool {
	_, isCurrent := manager.SessionKey(accountID, version)
	return isCurrent
}

func (manager *SessionManager) CSRF(accountID, version int64) string {
	session := manager.get(accountID)
	if session == nil {
		return ""
	}
	session.mutex.RLock()
	defer session.mutex.RUnlock()
	if session.secretVersion != version {
		return ""
	}
	return session.csrfToken
}

func (manager *SessionManager) setCSRF(accountID, version int64, token string) {
	session := manager.get(accountID)
	if session == nil || token == "" {
		return
	}
	session.mutex.Lock()
	defer session.mutex.Unlock()
	if session.secretVersion == version {
		session.csrfToken = token
	}
}

func (manager *SessionManager) Remove(accountID int64) {
	manager.mutex.Lock()
	session := manager.sessions[accountID]
	delete(manager.sessions, accountID)
	delete(manager.browserIDs, accountID)
	manager.mutex.Unlock()
	if session != nil {
		session.close()
	}
}

func (manager *SessionManager) Lock() {
	manager.mutex.Lock()
	old := manager.sessions
	manager.sessions = make(map[int64]*runtimeSession)
	manager.locked = true
	manager.mutex.Unlock()
	for _, session := range old {
		session.close()
	}
}

func (manager *SessionManager) runtime(accountID int64, record accounts.SessionRecord) (*runtimeSession, error) {
	manager.mutex.Lock()
	defer manager.mutex.Unlock()
	if manager.locked {
		return nil, &Error{Kind: KindVaultLocked, Message: "The vault is locked. Unlock it first."}
	}
	if session := manager.sessions[accountID]; session != nil {
		return session, nil
	}
	session := newRuntimeSession(record.SecretVersion, manager.browserIDLocked(accountID, ""))
	manager.sessions[accountID] = session
	return session, nil
}

func (manager *SessionManager) get(accountID int64) *runtimeSession {
	manager.mutex.RLock()
	defer manager.mutex.RUnlock()
	if manager.locked {
		return nil
	}
	return manager.sessions[accountID]
}

func newRuntimeSession(version int64, browserID string) *runtimeSession {
	ctx, cancel := context.WithCancel(context.Background())
	return &runtimeSession{
		secretVersion: version,
		browserID:     browserID,
		context:       ctx,
		cancel:        cancel,
	}
}

func (session *runtimeSession) close() {
	session.mutex.Lock()
	session.cancel()
	session.csrfToken = ""
	session.mutex.Unlock()
}

func copyTime(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	copied := *value
	return &copied
}
