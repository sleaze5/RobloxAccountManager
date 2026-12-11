package services

import (
	"context"
	"net/http"
)

// EventRSVPStatus is how the account answered an event: Roblox calls the answer
// an RSVP.
type EventRSVPStatus string

const (
	EventRSVPNone     EventRSVPStatus = "none"
	EventRSVPGoing    EventRSVPStatus = "going"
	EventRSVPNotGoing EventRSVPStatus = "notGoing"
)

func eventAddress(eventID, suffix string) string {
	return "https://apis.roblox.com/virtual-events/v1/virtual-events/" + eventID + suffix
}

// EventRSVPStatus reads how the account answered the event.
func (service *Users) EventRSVPStatus(ctx context.Context, accountID, version int64, eventID string) (EventRSVPStatus, error) {
	const endpoint = "event-rsvp-status"
	if !gameEventIDPattern.MatchString(eventID) {
		return "", invalidProfileDetails(endpoint)
	}
	var payload struct {
		ID             string `json:"id"`
		UserRSVPStatus string `json:"userRsvpStatus"`
	}
	if err := service.readAccountDetails(ctx, accountID, version, endpoint, eventAddress(eventID, ""), &payload); err != nil {
		return "", err
	}
	if payload.ID != eventID {
		return "", invalidProfileDetails(endpoint)
	}
	switch status := EventRSVPStatus(payload.UserRSVPStatus); status {
	case EventRSVPGoing, EventRSVPNotGoing:
		return status, nil
	default:
		// Roblox also answers maybeGoing, which its website never sends.
		return EventRSVPNone, nil
	}
}

// EventRSVPCounts reads how many users go to the event and how many do not.
func (service *Users) EventRSVPCounts(ctx context.Context, accountID, version int64, eventID string) (going, notGoing int64, err error) {
	const endpoint = "event-rsvp-counts"
	if !gameEventIDPattern.MatchString(eventID) {
		return 0, 0, invalidProfileDetails(endpoint)
	}
	var payload struct {
		Counters *struct {
			Going    int64 `json:"going"`
			NotGoing int64 `json:"notGoing"`
		} `json:"counters"`
	}
	if err := service.readAccountDetails(ctx, accountID, version, endpoint, eventAddress(eventID, "/rsvps/counters"), &payload); err != nil {
		return 0, 0, err
	}
	if payload.Counters == nil {
		return 0, 0, invalidProfileDetails(endpoint)
	}
	return max(payload.Counters.Going, 0), max(payload.Counters.NotGoing, 0), nil
}

// EventGoingUserIDs reads the first page of the users who go to the event,
// which Roblox lists 25 at a time.
func (service *Users) EventGoingUserIDs(ctx context.Context, accountID, version int64, eventID string) ([]int64, error) {
	const endpoint = "event-rsvps"
	if !gameEventIDPattern.MatchString(eventID) {
		return nil, invalidProfileDetails(endpoint)
	}
	var payload struct {
		Data *[]struct {
			UserID     int64  `json:"userId"`
			RSVPStatus string `json:"rsvpStatus"`
		} `json:"data"`
	}
	if err := service.readAccountDetails(ctx, accountID, version, endpoint, eventAddress(eventID, "/rsvps"), &payload); err != nil {
		return nil, err
	}
	if payload.Data == nil {
		return nil, invalidProfileDetails(endpoint)
	}
	userIDs := make([]int64, 0, len(*payload.Data))
	for _, rsvp := range *payload.Data {
		if rsvp.UserID > 0 && EventRSVPStatus(rsvp.RSVPStatus) == EventRSVPGoing {
			userIDs = append(userIDs, rsvp.UserID)
		}
	}
	return userIDs, nil
}

// SetEventRSVP answers the event as going or not going, as the Join Event
// button of the Roblox website does.
func (service *Users) SetEventRSVP(ctx context.Context, accountID, version int64, eventID string, isGoing bool) error {
	const endpoint = "event-rsvp-update"
	if !gameEventIDPattern.MatchString(eventID) {
		return invalidProfileDetails(endpoint)
	}
	status := EventRSVPNotGoing
	if isGoing {
		status = EventRSVPGoing
	}
	_, err := service.writeAccount(ctx, accountID, version, endpoint, http.MethodPost, eventAddress(eventID, "/rsvps"), map[string]EventRSVPStatus{"rsvpStatus": status})
	return err
}
