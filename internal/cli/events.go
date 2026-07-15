package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"os/signal"

	"github.com/joysticktv/jtv/internal/auth"
	"github.com/joysticktv/jtv/internal/config"
	"github.com/joysticktv/jtv/internal/events"
	"github.com/joysticktv/jtv/internal/gateway"
	"github.com/spf13/cobra"
)

func init() {
	eventsCmd := &cobra.Command{Use: "events", Short: "Work with the realtime event gateway"}

	var asJSON, raw bool
	var eventVersion string
	tailCmd := &cobra.Command{
		Use:   "tail",
		Short: "Stream realtime gateway events until interrupted",
		Long: `Stream realtime gateway events.

By default each event prints as a human-readable line. With --json, each event
prints as one JSON object per line (JSON Lines) — pipe it into jq, a webhook, or
your own script. With --raw, the untouched gateway envelope is emitted instead.`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := auth.Load()
			if err != nil {
				return err
			}
			// Signal-aware context so Ctrl-C disconnects cleanly.
			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt)
			defer stop()

			token, err := auth.AccessToken(ctx, s)
			if err != nil {
				return err
			}

			version := s.EventVersion
			if version == "" {
				version = "v2"
			}
			if eventVersion != "" {
				version = eventVersion
			}

			enc := json.NewEncoder(os.Stdout)
			gw := &gateway.Client{
				CableURL:     config.CableURL(s.BaseURL),
				Token:        token,
				EventVersion: version,
				Insecure:     s.Insecure,
				OnStatus:     func(m string) { fmt.Fprintln(os.Stderr, "· "+m) },
			}
			if raw {
				gw.SetRaw(func(env map[string]any) { _ = enc.Encode(env) })
			} else if asJSON {
				gw.OnEvent = func(e events.Event) { _ = enc.Encode(e) }
			} else {
				gw.OnEvent = func(e events.Event) { fmt.Println(e.Describe()) }
			}

			fmt.Fprintf(os.Stderr, "· connecting to %s (event_version=%s)\n", config.CableURL(s.BaseURL), version)
			return gw.Run(ctx)
		},
	}
	tailCmd.Flags().BoolVar(&asJSON, "json", false, "emit one JSON object per event (JSON Lines)")
	tailCmd.Flags().BoolVar(&raw, "raw", false, "emit the raw gateway envelope instead of decoded events")
	tailCmd.Flags().StringVar(&eventVersion, "event-version", "", "envelope version: v1 or v2 (default v2)")

	eventsCmd.AddCommand(tailCmd)
	rootCmd.AddCommand(eventsCmd)
}
