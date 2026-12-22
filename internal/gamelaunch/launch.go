package gamelaunch

import (
	"context"
	"errors"
)

var ErrDesktopUnavailable = errors.New("a non-admin Windows desktop is unavailable")

const protocolUnavailable = "Could not find Roblox. Install Roblox and try again."

// ClientError is a launch failure whose Message is a complete sentence for the user.
type ClientError struct {
	Message string
}

func (err *ClientError) Error() string {
	if err == nil {
		return ""
	}
	return err.Message
}

// ShareType values are the type parameter of a Roblox share link. Roblox calls
// a game invite ExperienceInvite.
type ShareType string

const (
	ShareServer     ShareType = "Server"
	ShareGameInvite ShareType = "ExperienceInvite"
)

type Request struct {
	PlaceID      int64
	ServerID     string
	UserID       int64
	Username     string
	ShareCode    string
	ShareType    ShareType
	LinkCode     string
	AccessCode   string
	Teleport     bool
	DirectLaunch bool
	PlayerPath   string
	LaunchData   string
}

func (request Request) HasDestination() bool {
	return request.PlaceID != 0 || request.UserID != 0 || request.Username != "" || request.ShareCode != ""
}

type Launcher interface {
	// RequirePlayer returns an error when the system has no Roblox to launch, so
	// that a launch can stop before it closes clients or requests tickets.
	RequirePlayer(Request) error
	Launch(context.Context, string, string, Request) error
	LaunchProtocol(context.Context, string) error
	CommandLine(context.Context, string, string, Request) (string, error)
}
