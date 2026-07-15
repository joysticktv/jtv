package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func init() {
	modCmd := &cobra.Command{Use: "mod", Short: "Moderate chat by message id (chat:moderate)"}

	action := func(use, short, verb string, fn func(cmd *cobra.Command, id string) error) *cobra.Command {
		return &cobra.Command{
			Use: use, Short: short, Args: cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				if err := fn(cmd, args[0]); err != nil {
					return err
				}
				fmt.Printf("%s %s.\n", verb, args[0])
				return nil
			},
		}
	}

	modCmd.AddCommand(
		action("delete <message-id>", "Delete a chat message", "Deleted", func(cmd *cobra.Command, id string) error {
			c, _, err := client(cmd.Context())
			if err != nil {
				return err
			}
			return c.DeleteMessage(cmd.Context(), id)
		}),
		action("mute <message-id>", "Time out the author of a message", "Muted author of", func(cmd *cobra.Command, id string) error {
			c, _, err := client(cmd.Context())
			if err != nil {
				return err
			}
			return c.MuteAuthor(cmd.Context(), id)
		}),
		action("ban <message-id>", "Ban the author of a message", "Banned author of", func(cmd *cobra.Command, id string) error {
			c, _, err := client(cmd.Context())
			if err != nil {
				return err
			}
			return c.BanAuthor(cmd.Context(), id)
		}),
		action("unban <username>", "Unban a user by username", "Unbanned", func(cmd *cobra.Command, username string) error {
			c, _, err := client(cmd.Context())
			if err != nil {
				return err
			}
			return c.Unban(cmd.Context(), username)
		}),
	)
	rootCmd.AddCommand(modCmd)
}
