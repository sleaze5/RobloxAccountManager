package services

import (
	"cmp"
	"context"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/sleaze5/RobloxAccountManager/internal/games"
)

const (
	// maxGameEvents bounds the upcoming events of a game. Roblox lists them
	// in one page.
	maxGameEvents = 50
	// maxPastGameEvents is how many ended events the app shows.
	maxPastGameEvents = 5
	// maxCountedGameEvents bounds the count requests, one per event.
	maxCountedGameEvents    = 10
	maxGameEventTextLength  = 200
	maxGameEventDescription = 4000
	gameEventTimeLayoutUTC  = "2006-01-02T15:04:05Z"
	gameEventsOperationName = "game-events"
)

var gameEventIDPattern = regexp.MustCompile(`^\d{1,32}$`)

// listedGameEvent is an event as the virtual-events API lists it. Roblox
// calls an event a virtual event or an experience event.
type listedGameEvent struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Subtitle    string `json:"subtitle"`
	Description string `json:"description"`
	Host        *struct {
		HostName         string `json:"hostName"`
		HasVerifiedBadge bool   `json:"hasVerifiedBadge"`
		HostType         string `json:"hostType"`
		HostID           int64  `json:"hostId"`
	} `json:"host"`
	EventTime struct {
		StartUtc string `json:"startUtc"`
		EndUtc   string `json:"endUtc"`
	} `json:"eventTime"`
	Thumbnails []struct {
		MediaID int64 `json:"mediaId"`
		Rank    int   `json:"rank"`
	} `json:"thumbnails"`
	// UniverseID is the game of the event, which the group events name.
	UniverseID int64 `json:"universeId"`
}

// Events reads the live and upcoming events of the universe, then its most
// recent ended events. Roblox lists them without a signed-in request. Shape
// from the virtual-events API, as RoValra reads it. Verified on 2026-12-11.
func (service *Games) Events(ctx context.Context, universeID int64, now time.Time) ([]games.Event, error) {
	path := "/virtual-events/v1/universes/" + strconv.FormatInt(universeID, 10) + "/virtual-events"
	nowUTC := now.UTC().Format(gameEventTimeLayoutUTC)
	var upcoming struct {
		Data *[]listedGameEvent `json:"data"`
	}
	if err := service.get(ctx, gameEventsOperationName, "apis.roblox.com", path, url.Values{"fromUtc": {nowUTC}}, &upcoming); err != nil {
		return nil, err
	}
	if upcoming.Data == nil || len(*upcoming.Data) > maxGameEvents {
		return nil, gameDataError("Could not load the events. Try again later.")
	}
	var past struct {
		Data *[]listedGameEvent `json:"data"`
	}
	pastPath := "/virtual-events/v2/universes/" + strconv.FormatInt(universeID, 10) + "/experience-events"
	pastParameters := url.Values{"endsBefore": {nowUTC}, "visibility": {"public"}, "limit": {strconv.Itoa(maxPastGameEvents)}}
	if err := service.get(ctx, gameEventsOperationName, "apis.roblox.com", pastPath, pastParameters, &past); err != nil {
		return nil, err
	}
	if past.Data == nil || len(*past.Data) > maxPastGameEvents {
		return nil, gameDataError("Could not load the events. Try again later.")
	}
	events := gameEventsFromListed(*upcoming.Data, now)
	if err := service.addGoingCounts(ctx, events); err != nil {
		return nil, err
	}
	return append(events, gameEventsFromListed(*past.Data, now)...), nil
}

// GroupEvents reads the live and upcoming events that the group hosts, then
// its most recent ended events, each with its game. Roblox lists the events
// of a group in pages of 25, newest first, without a signed-in request.
// Verified on 2026-12-11.
func (service *Games) GroupEvents(ctx context.Context, groupID int64, now time.Time) ([]games.Event, error) {
	var payload struct {
		Data *[]listedGameEvent `json:"data"`
	}
	path := "/virtual-events/v1/virtual-events/groups/" + strconv.FormatInt(groupID, 10)
	if err := service.get(ctx, gameEventsOperationName, "apis.roblox.com", path, nil, &payload); err != nil {
		return nil, err
	}
	if payload.Data == nil || len(*payload.Data) > maxGameEvents {
		return nil, gameDataError("Could not load the events. Try again later.")
	}
	events, nowMs := gameEventsFromListed(*payload.Data, now), now.UnixMilli()
	upcomingCount := slices.IndexFunc(events, func(event games.Event) bool { return event.EndsAtMs <= nowMs })
	if upcomingCount < 0 {
		upcomingCount = len(events)
	}
	events = events[:min(len(events), upcomingCount+maxPastGameEvents)]
	if err := service.addGoingCounts(ctx, events[:upcomingCount]); err != nil {
		return nil, err
	}
	if err := service.addEventGames(ctx, events); err != nil {
		// The events still list without their games, which the details leave
		// out.
		service.logger.WarnContext(ctx, "group event games unavailable", "operation", gameEventsOperationName, "error", err)
	}
	return events, ctx.Err()
}

// addGoingCounts reads the going count of the first events. An event whose
// count Roblox does not answer keeps a nil count.
func (service *Games) addGoingCounts(ctx context.Context, events []games.Event) error {
	for index := range min(len(events), maxCountedGameEvents) {
		goingCount, err := service.eventGoingCount(ctx, events[index].EventID)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			// The event still lists without its count, which the frontend
			// leaves out.
			service.logger.WarnContext(ctx, "game event count unavailable", "operation", gameEventsOperationName, "error", err)
			continue
		}
		events[index].GoingCount = &goingCount
	}
	return nil
}

// addEventGames names the game of each event, by the root place of its
// universe.
func (service *Games) addEventGames(ctx context.Context, events []games.Event) error {
	universeIDs := []int64{}
	for _, event := range events {
		if event.UniverseID > 0 && !slices.Contains(universeIDs, event.UniverseID) {
			universeIDs = append(universeIDs, event.UniverseID)
		}
	}
	places, err := service.placesInOrder(ctx, universeIDs)
	if err != nil {
		return err
	}
	placesByUniverseID := make(map[int64]games.Place, len(places))
	for _, place := range places {
		placesByUniverseID[place.UniverseID] = place
	}
	for index := range events {
		if place, exists := placesByUniverseID[events[index].UniverseID]; exists {
			events[index].Game = &place
		}
	}
	return nil
}

// eventGoingCount reads how many users said that they go to the event.
func (service *Games) eventGoingCount(ctx context.Context, eventID string) (int64, error) {
	var payload struct {
		Counters *struct {
			Going int64 `json:"going"`
		} `json:"counters"`
	}
	path := "/virtual-events/v1/virtual-events/" + eventID + "/rsvps/counters"
	if err := service.get(ctx, gameEventsOperationName, "apis.roblox.com", path, nil, &payload); err != nil {
		return 0, err
	}
	if payload.Counters == nil {
		return 0, gameDataError("Roblox did not return the event count.")
	}
	return max(payload.Counters.Going, 0), nil
}

// gameEventsFromListed keeps the valid events, live and upcoming events by
// start, then ended events by end, most recent first.
func gameEventsFromListed(listedEvents []listedGameEvent, now time.Time) []games.Event {
	events := []games.Event{}
	for _, listedEvent := range listedEvents {
		title := boundedText(listedEvent.Title, maxGameEventTextLength)
		startsAtMs, endsAtMs := robloxTimeMs(listedEvent.EventTime.StartUtc), robloxTimeMs(listedEvent.EventTime.EndUtc)
		if !gameEventIDPattern.MatchString(listedEvent.ID) || title == "" || startsAtMs <= 0 || endsAtMs < startsAtMs {
			continue
		}
		event := games.Event{
			EventID: listedEvent.ID, Title: title, StartsAtMs: startsAtMs, EndsAtMs: endsAtMs,
			Subtitle:    boundedText(listedEvent.Subtitle, maxGameEventTextLength),
			Description: boundedText(listedEvent.Description, maxGameEventDescription),
		}
		if games.ValidID(listedEvent.UniverseID) {
			event.UniverseID = listedEvent.UniverseID
		}
		if host := listedEvent.Host; host != nil {
			hostType := map[string]string{"user": "User", "group": "Group"}[strings.ToLower(host.HostType)]
			if validGameCreator(host.HostID, hostType) {
				event.Host = &games.EventHost{ID: host.HostID, Type: hostType, Name: boundedText(host.HostName, maxGameEventTextLength), HasVerifiedBadge: host.HasVerifiedBadge}
			}
		}
		// Roblox ranks the images of an event from 0, the first.
		imageRank := 0
		for _, thumbnail := range listedEvent.Thumbnails {
			if games.ValidID(thumbnail.MediaID) && (event.ImageID == 0 || thumbnail.Rank < imageRank) {
				event.ImageID, imageRank = thumbnail.MediaID, thumbnail.Rank
			}
		}
		events = append(events, event)
	}
	nowMs := now.UnixMilli()
	slices.SortStableFunc(events, func(first, second games.Event) int {
		firstEnded, secondEnded := first.EndsAtMs <= nowMs, second.EndsAtMs <= nowMs
		if firstEnded != secondEnded {
			return compareBooleans(firstEnded, secondEnded)
		}
		if firstEnded {
			return cmp.Compare(second.EndsAtMs, first.EndsAtMs)
		}
		return cmp.Compare(first.StartsAtMs, second.StartsAtMs)
	})
	return events
}

// compareBooleans orders false before true.
func compareBooleans(first, second bool) int {
	switch {
	case first == second:
		return 0
	case first:
		return 1
	}
	return -1
}
