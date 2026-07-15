package cli

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

func init() {
	var method, input string
	apiCmd := &cobra.Command{
		Use:   "api <path>",
		Short: "Make an authenticated request to any Bot API endpoint",
		Long: `Make an authenticated request to an arbitrary Bot API endpoint and print the
raw response — the escape hatch for endpoints jtv has no dedicated command for.

Examples:
  jtv api api/v1/me/stream
  jtv api -X POST api/v1/chat/messages --input body.json
  echo '{"text":"gg"}' | jtv api -X POST api/v1/chat/messages --input -`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, _, err := client(cmd.Context())
			if err != nil {
				return err
			}

			var body []byte
			switch input {
			case "":
			case "-":
				if body, err = io.ReadAll(os.Stdin); err != nil {
					return err
				}
			default:
				if body, err = os.ReadFile(input); err != nil {
					return err
				}
			}

			status, respBody, err := c.Do(cmd.Context(), strings.ToUpper(method), args[0], body)
			if err != nil {
				return err
			}
			// Print the body regardless; signal HTTP failures via exit status.
			if len(respBody) > 0 {
				fmt.Println(strings.TrimRight(string(respBody), "\n"))
			}
			if status < 200 || status >= 300 {
				return fmt.Errorf("HTTP %d", status)
			}
			return nil
		},
	}
	apiCmd.Flags().StringVarP(&method, "method", "X", "GET", "HTTP method")
	apiCmd.Flags().StringVar(&input, "input", "", "request body: a file path, or - for stdin")
	rootCmd.AddCommand(apiCmd)
}
