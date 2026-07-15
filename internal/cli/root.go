// Package cli wires the jtv subcommands together.
package cli

import (
	"context"
	"os"

	"github.com/joysticktv/jtv/internal/api"
	"github.com/joysticktv/jtv/internal/auth"
	"github.com/spf13/cobra"
)

// version is overridable at build time:
// -ldflags "-X github.com/joysticktv/jtv/internal/cli.version=v1.2.3"
var version = "dev"

var rootCmd = &cobra.Command{
	Use:   "jtv",
	Short: "A command-line client for JoystickTV bots",
	Long: `jtv is a portable command-line client for the JoystickTV bot API.

Authenticate once, then read stream state, post and moderate chat, and tail the
realtime event gateway as JSON — composable with jq, your Stream Deck, cron, or
anything else that speaks stdin/stdout.`,
	SilenceUsage:  true,
	Version:       version,
	SilenceErrors: false,
}

// Execute runs the root command; a non-nil error exits with status 1.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

// client loads the saved session and returns an API client with a valid (auto
// refreshed) access token.
func client(ctx context.Context) (*api.Client, *auth.Session, error) {
	s, err := auth.Load()
	if err != nil {
		return nil, nil, err
	}
	token, err := auth.AccessToken(ctx, s)
	if err != nil {
		return nil, nil, err
	}
	return api.New(s.BaseURL, token, s.Insecure), s, nil
}
