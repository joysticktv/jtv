package cli

import (
	"fmt"
	"strings"

	"github.com/joysticktv/jtv/internal/auth"
	"github.com/spf13/cobra"
)

func init() {
	sayCmd := &cobra.Command{
		Use:   "say <message>",
		Short: "Post a chat message as the bot (chat:write)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, _, err := client(cmd.Context())
			if err != nil {
				return err
			}
			if err := c.SendMessage(cmd.Context(), args[0]); err != nil {
				return err
			}
			fmt.Println("Sent:", args[0])
			return nil
		},
	}

	streamCmd := &cobra.Command{Use: "stream", Short: "Read or update the channel's stream (stream:read / stream:manage)"}

	streamShow := &cobra.Command{
		Use:   "show",
		Short: "Show live state, title, and viewer count (stream:read)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, _, err := client(cmd.Context())
			if err != nil {
				return err
			}
			data, err := c.Stream(cmd.Context())
			if err != nil {
				return err
			}
			fmt.Printf("live:    %v\n", data["live"])
			fmt.Printf("title:   %v\n", data["stream_title"])
			fmt.Printf("viewers: %v\n", data["view_count"])
			if at, ok := data["live_at"].(string); ok && at != "" {
				fmt.Printf("live_at: %s\n", at)
			}
			return nil
		},
	}

	var setTitle, setWelcome string
	var setTags []string
	streamSet := &cobra.Command{
		Use:   "set",
		Short: "Update stream title / welcome / tags (stream:manage)",
		Long: `Update the channel's stream settings. Only the flags you pass are changed.

Tags run through the same moderation pipeline as the streamer UI, so new tags
land as "Needs Review" and aren't applied until approved.`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			fields := map[string]any{}
			if cmd.Flags().Changed("title") {
				fields["stream_title"] = setTitle
			}
			if cmd.Flags().Changed("welcome") {
				fields["chat_welcome_message"] = setWelcome
			}
			if cmd.Flags().Changed("tag") {
				fields["tags"] = setTags
			}
			if len(fields) == 0 {
				return fmt.Errorf("nothing to set — pass --title, --welcome, and/or --tag")
			}
			c, _, err := client(cmd.Context())
			if err != nil {
				return err
			}
			if _, err := c.UpdateStream(cmd.Context(), fields); err != nil {
				return err
			}
			fmt.Println("Stream updated.")
			return nil
		},
	}
	streamSet.Flags().StringVar(&setTitle, "title", "", "new stream title")
	streamSet.Flags().StringVar(&setWelcome, "welcome", "", "new chat welcome message")
	streamSet.Flags().StringArrayVar(&setTags, "tag", nil, "tag to set (repeatable; replaces the full list)")
	streamCmd.AddCommand(streamShow, streamSet)

	whisperCmd := &cobra.Command{
		Use:   "whisper <username> <message>",
		Short: "Send a whisper to a user (chat:whisper:write)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, _, err := client(cmd.Context())
			if err != nil {
				return err
			}
			if err := c.Whisper(cmd.Context(), args[0], args[1]); err != nil {
				return err
			}
			fmt.Printf("Whispered %s.\n", args[0])
			return nil
		},
	}

	whoamiCmd := &cobra.Command{
		Use:   "whoami",
		Short: "Show the bot identity and granted scopes",
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, s, err := client(cmd.Context())
			if err != nil {
				return err
			}
			if claims, ok := auth.DecodeClaims(s.AccessToken); ok {
				fmt.Println("From the access token (JWT claims):")
				fmt.Printf("  bot_id:     %s\n", claims.BotID)
				fmt.Printf("  channel_id: %s\n", claims.ChannelID)
				fmt.Printf("  scopes:     %s\n", strings.Join(claims.Scopes, ", "))
			}
			identity, err := c.Identity(cmd.Context())
			if err != nil {
				return err
			}
			fmt.Println("\nFrom GET /api/v1/me/identity:")
			for k, v := range identity {
				fmt.Printf("  %s: %v\n", k, v)
			}
			return nil
		},
	}

	rootCmd.AddCommand(sayCmd, streamCmd, whoamiCmd, whisperCmd)
}
