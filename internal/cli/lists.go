package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func init() {
	printList := func(cmd *cobra.Command, fetch func() ([]string, error)) error {
		names, err := fetch()
		if err != nil {
			return err
		}
		for _, n := range names {
			fmt.Println(n)
		}
		return nil
	}

	var perPage int

	followersCmd := &cobra.Command{
		Use:   "followers",
		Short: "List followers, usernames only (followers:read)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, _, err := client(cmd.Context())
			if err != nil {
				return err
			}
			return printList(cmd, func() ([]string, error) { return c.Followers(cmd.Context(), perPage) })
		},
	}
	followersCmd.Flags().IntVar(&perPage, "per-page", 20, "results per page (max 100)")

	subscribersCmd := &cobra.Command{
		Use:   "subscribers",
		Short: "List subscribers, usernames only (subscribers:read)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, _, err := client(cmd.Context())
			if err != nil {
				return err
			}
			return printList(cmd, func() ([]string, error) { return c.Subscribers(cmd.Context(), perPage) })
		},
	}
	subscribersCmd.Flags().IntVar(&perPage, "per-page", 20, "results per page (max 100)")

	moderatorsCmd := &cobra.Command{Use: "moderators", Short: "List or manage channel moderators"}

	modsList := &cobra.Command{
		Use:   "list",
		Short: "List moderators, usernames only (moderators:read)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, _, err := client(cmd.Context())
			if err != nil {
				return err
			}
			return printList(cmd, func() ([]string, error) { return c.Moderators(cmd.Context(), 100) })
		},
	}

	modsAdd := &cobra.Command{
		Use:   "add <username>",
		Short: "Add a moderator (moderators:manage)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, _, err := client(cmd.Context())
			if err != nil {
				return err
			}
			if err := c.AddModerator(cmd.Context(), args[0]); err != nil {
				return err
			}
			fmt.Printf("Added %s as a moderator.\n", args[0])
			return nil
		},
	}

	modsRemove := &cobra.Command{
		Use:   "remove <username>",
		Short: "Remove a moderator (moderators:manage)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, _, err := client(cmd.Context())
			if err != nil {
				return err
			}
			if err := c.RemoveModerator(cmd.Context(), args[0]); err != nil {
				return err
			}
			fmt.Printf("Removed %s as a moderator.\n", args[0])
			return nil
		},
	}

	moderatorsCmd.AddCommand(modsList, modsAdd, modsRemove)
	rootCmd.AddCommand(followersCmd, subscribersCmd, moderatorsCmd)
}
