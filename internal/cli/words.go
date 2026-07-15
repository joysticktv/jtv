package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func init() {
	wordsCmd := &cobra.Command{Use: "words", Short: "Manage banned words (stream:manage)"}

	listCmd := &cobra.Command{
		Use: "list", Short: "List the banned words",
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, _, err := client(cmd.Context())
			if err != nil {
				return err
			}
			list, err := c.BannedWords(cmd.Context())
			if err != nil {
				return err
			}
			for _, w := range list {
				fmt.Println(w)
			}
			return nil
		},
	}

	addCmd := &cobra.Command{
		Use: "add <word>", Short: "Add a banned word", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, _, err := client(cmd.Context())
			if err != nil {
				return err
			}
			list, err := c.AddBannedWord(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			fmt.Printf("Added. %d banned word(s).\n", len(list))
			return nil
		},
	}

	removeCmd := &cobra.Command{
		Use: "remove <word>", Short: "Remove a banned word", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, _, err := client(cmd.Context())
			if err != nil {
				return err
			}
			list, err := c.RemoveBannedWord(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			fmt.Printf("Removed. %d banned word(s).\n", len(list))
			return nil
		},
	}

	wordsCmd.AddCommand(listCmd, addCmd, removeCmd)
	rootCmd.AddCommand(wordsCmd)
}
