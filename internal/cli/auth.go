package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/joysticktv/jtv/internal/auth"
	"github.com/joysticktv/jtv/internal/config"
	"github.com/spf13/cobra"
)

func init() {
	authCmd := &cobra.Command{Use: "auth", Short: "Authenticate with JoystickTV"}

	var clientID, baseURL string
	var insecure bool
	loginCmd := &cobra.Command{
		Use:   "login",
		Short: "Authorize via PKCE (opens a browser) and save the session",
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg := config.FromEnv()
			if clientID != "" {
				cfg.ClientID = clientID
			}
			if baseURL != "" {
				cfg.BaseURL = strings.TrimRight(baseURL, "/")
			}
			if insecure {
				cfg.Insecure = true
			}
			s, err := auth.Login(cmd.Context(), cfg)
			if err != nil {
				return err
			}
			fmt.Println("\n✓ Logged in.")
			if claims, ok := auth.DecodeClaims(s.AccessToken); ok {
				fmt.Printf("  bot:    %s\n", claims.BotID)
				fmt.Printf("  scopes: %s\n", strings.Join(claims.Scopes, ", "))
			}
			return nil
		},
	}
	loginCmd.Flags().StringVar(&clientID, "client-id", "", "OAuth client id (overrides $JTV_CLIENT_ID)")
	loginCmd.Flags().StringVar(&baseURL, "base-url", "", "JoystickTV base URL (overrides $JTV_BASE_URL)")
	loginCmd.Flags().BoolVar(&insecure, "insecure", false, "skip TLS verification (self-signed dev cert)")

	statusCmd := &cobra.Command{
		Use:   "status",
		Short: "Show the current session",
		RunE: func(_ *cobra.Command, _ []string) error {
			s, err := auth.Load()
			if err != nil {
				return err
			}
			fmt.Printf("host:   %s\n", s.BaseURL)
			claims, ok := auth.DecodeClaims(s.AccessToken)
			if !ok {
				fmt.Println("token:  (unreadable)")
				return nil
			}
			fmt.Printf("bot:    %s\n", claims.BotID)
			fmt.Printf("channel:%s\n", claims.ChannelID)
			fmt.Printf("scopes: %s\n", strings.Join(claims.Scopes, ", "))
			if !claims.ExpiresAt.IsZero() {
				remaining := time.Until(claims.ExpiresAt).Round(time.Second)
				state := "valid"
				if remaining <= 0 {
					state = "expired (will refresh on next use)"
				}
				fmt.Printf("token:  %s, expires %s (%s)\n", state, claims.ExpiresAt.Format(time.RFC3339), remaining)
			}
			return nil
		},
	}

	logoutCmd := &cobra.Command{
		Use:   "logout",
		Short: "Revoke the grant (RFC 7009) and delete the local session",
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := auth.Load()
			if err != nil {
				return err
			}
			auth.Revoke(cmd.Context(), s)
			if err := auth.Clear(); err != nil {
				return err
			}
			fmt.Println("Logged out.")
			return nil
		},
	}

	introspectCmd := &cobra.Command{
		Use:   "introspect",
		Short: "Introspect the current access token (RFC 7662)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := auth.Load()
			if err != nil {
				return err
			}
			out, err := auth.Introspect(cmd.Context(), s)
			if err != nil {
				return err
			}
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(out)
		},
	}

	authCmd.AddCommand(loginCmd, statusCmd, logoutCmd, introspectCmd)
	rootCmd.AddCommand(authCmd)
}
