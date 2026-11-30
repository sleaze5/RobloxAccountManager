package roblox

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/sleaze5/RobloxAccountManager/internal/accounts"
)

type CookieValidation struct {
	Identity  accounts.Identity
	Cookie    string
	BrowserID string
	ExpiresAt *time.Time
	// Moderation is set when Roblox moderated the account. The cookie still
	// works, so the account can be saved.
	Moderation *accounts.Moderation
}

func (client *Client) ValidateCookie(ctx context.Context, cookie, browserID string) (CookieValidation, error) {
	normalized, err := accounts.NormalizeCookie(cookie)
	if err != nil {
		return CookieValidation{}, &Error{Kind: KindInvalidCookieInput, Endpoint: "cookie-import", Message: "Could not check the cookie. Paste one .ROBLOSECURITY cookie without quotes or line breaks.", Cause: err}
	}
	cookie = normalized
	if browserID == "" {
		browserID = NewBrowserID()
	}
	requestContext, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	validation := CookieValidation{Cookie: cookie, BrowserID: browserID}
	for attempt := 1; attempt <= 3; attempt++ {
		response, retry, err := client.sendCookieValidation(requestContext, validation, AuthenticatedUserURL, attempt)
		if err != nil {
			return CookieValidation{}, err
		}
		if retry {
			continue
		}
		if err := applyValidationCookies(response, &validation); err != nil {
			return CookieValidation{}, err
		}
		cookieValidation, retry, err := client.cookieValidationResponse(requestContext, response, validation, attempt)
		if retry {
			continue
		}
		return cookieValidation, err
	}
	return CookieValidation{}, &Error{Kind: KindProtocol, Endpoint: "cookie-import", Message: "Could not check the cookie. Try again.", Cause: io.EOF}
}

func (client *Client) sendCookieValidation(ctx context.Context, validation CookieValidation, address string, attempt int) (*Response, bool, error) {
	request, err := newCookieRequest(ctx, address, validation.Cookie, validation.BrowserID)
	if err != nil {
		return nil, false, &Error{Kind: KindProtocol, Endpoint: "cookie-import", Message: "Could not check the cookie. Try again.", Cause: err}
	}
	release, err := client.limits.acquire(ctx, request.URL.Hostname(), 0)
	if err != nil {
		return nil, false, contextError("cookie-import", err)
	}
	response, err := client.http.Do(request)
	if err != nil {
		release()
		if ctx.Err() != nil {
			return nil, false, contextError("cookie-import", ctx.Err())
		}
		if attempt < 3 && retryableTransport(err) {
			if err := waitForRetry(ctx, backoff(attempt, secureSample())); err != nil {
				return nil, false, contextError("cookie-import", err)
			}
			return nil, true, nil
		}
		return nil, false, &Error{Kind: KindTransport, Endpoint: "cookie-import", Message: "Could not reach Roblox. The cookie was not saved. Try again.", Cause: err}
	}
	body, readError := readLimited(response.Body, defaultResponseLimit)
	response.Body.Close()
	release()
	if readError != nil {
		if ctx.Err() != nil {
			return nil, false, contextError("cookie-import", ctx.Err())
		}
		if errors.Is(readError, errResponseTooLarge) {
			return nil, false, &Error{Kind: KindResponseTooLarge, Endpoint: "cookie-import", Status: response.StatusCode, Message: "Could not check the cookie. Try again later.", Cause: readError}
		}
		return nil, false, &Error{Kind: KindTransport, Endpoint: "cookie-import", Status: response.StatusCode, Message: "Could not check the cookie. The cookie was not saved. Try again.", Cause: readError}
	}
	return &Response{Status: response.StatusCode, Header: response.Header, Body: body}, false, nil
}

func applyValidationCookies(response *Response, validation *CookieValidation) error {
	replacement, found, err := sessionCookieReplacement(response.Header)
	switch {
	case !found:
		return nil
	case err != nil:
		return &Error{Kind: KindProtocol, Endpoint: "cookie-import", Message: "Could not check the cookie. Try again later.", Cause: err}
	case replacement.deleted:
		return &Error{Kind: KindInvalidSession, Endpoint: "cookie-import", Status: response.Status, Message: "Roblox rejected this cookie."}
	case replacement.expired:
		return &Error{Kind: KindInvalidSession, Endpoint: "cookie-import", Status: response.Status, Message: "Roblox returned an expired cookie."}
	}
	validation.Cookie = replacement.value
	if replacement.expires != nil {
		validation.ExpiresAt = replacement.expires
	}
	return nil
}

func (client *Client) cookieValidationResponse(ctx context.Context, response *Response, validation CookieValidation, attempt int) (CookieValidation, bool, error) {
	switch {
	case response.Status >= 200 && response.Status < 300:
		cookieValidation, err := cookieValidationIdentity(response, validation)
		return cookieValidation, false, err
	case response.Status == http.StatusUnauthorized:
		return CookieValidation{}, false, &Error{Kind: KindInvalidSession, Endpoint: "cookie-import", Status: response.Status, Message: "Roblox rejected this cookie."}
	case isModeratedResponse(response):
		cookieValidation, err := client.moderatedCookieValidation(ctx, validation)
		return cookieValidation, false, err
	case response.Status == http.StatusForbidden:
		challengeType := strings.TrimSpace(response.Header.Get(challengeTypeHeader))
		if challengeType != "" {
			message := "Roblox requires user interaction before this cookie can be used."
			return CookieValidation{}, false, &Error{Kind: KindChallengeRequired, Endpoint: "cookie-import", Status: response.Status, Message: message}
		}
		return CookieValidation{}, false, &Error{Kind: KindForbidden, Endpoint: "cookie-import", Status: response.Status, Message: "Roblox rejected the cookie check."}
	case response.Status == http.StatusTooManyRequests:
		if shouldRetry, err := waitForCookieValidationRetry(ctx, response, attempt); shouldRetry || err != nil {
			return CookieValidation{}, shouldRetry, err
		}
		return CookieValidation{}, false, &Error{Kind: KindRateLimited, Endpoint: "cookie-import", Status: response.Status, Message: "Roblox is limiting cookie checks. " + retryAfterInstruction(response.Header)}
	case response.Status >= 500:
		if shouldRetry, err := waitForCookieValidationRetry(ctx, response, attempt); shouldRetry || err != nil {
			return CookieValidation{}, shouldRetry, err
		}
		return CookieValidation{}, false, &Error{Kind: KindServer, Endpoint: "cookie-import", Status: response.Status, Message: "Roblox is unavailable. The cookie was not saved. Try again later."}
	default:
		return CookieValidation{}, false, &Error{Kind: KindProtocol, Endpoint: "cookie-import", Status: response.Status, Message: fmt.Sprintf("Could not check the cookie. Roblox returned error %d. Try again later.", response.Status)}
	}
}

func waitForCookieValidationRetry(ctx context.Context, response *Response, attempt int) (bool, error) {
	delay := retryDelay(response.Header, attempt)
	if attempt >= 3 || !canWaitBeforeDeadline(ctx, delay) {
		return false, nil
	}
	if err := waitForRetry(ctx, delay); err != nil {
		return false, contextError("cookie-import", err)
	}
	return true, nil
}

func cookieValidationIdentity(response *Response, validation CookieValidation) (CookieValidation, error) {
	identity, ok := DecodeAuthenticatedUser(response.Body)
	if !ok {
		return CookieValidation{}, &Error{Kind: KindProtocol, Endpoint: "cookie-import", Status: response.Status, Message: "Could not check the cookie. Try again later."}
	}
	validation.Identity = identity
	return validation, nil
}
