//go:build linux

package gamelaunch

import (
	"context"
	"os/exec"
)

func New(preferred func() string) Launcher {
	return protocolLauncher{
		requirePlayer: func() error {
			_, _, err := resolveLinuxClient(preferred())
			return err
		},
		open: func(ctx context.Context, protocolURL string) error {
			return openLinuxClient(ctx, preferred(), protocolURL)
		},
	}
}

func openLinuxClient(ctx context.Context, preferred, protocolURL string) error {
	client, desktop, err := resolveLinuxClient(preferred)
	if err != nil {
		return err
	}
	gioPath, err := exec.LookPath("gio")
	if err != nil {
		return &ClientError{Message: "Could not find gio. Install gio to launch Roblox."}
	}
	command := exec.CommandContext(ctx, gioPath, "launch", desktop, protocolURL)
	if err := command.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return &ClientError{Message: "Could not start " + client.name + ". Try again."}
	}
	return nil
}
