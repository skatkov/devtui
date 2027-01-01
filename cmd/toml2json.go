package cmd

import (
	"fmt"

	"github.com/skatkov/devtui/internal/cmderror"
	"github.com/skatkov/devtui/internal/converter"
	"github.com/skatkov/devtui/internal/input"
	"github.com/skatkov/devtui/internal/ui"
	"github.com/skatkov/devtui/tui/root"
	"github.com/spf13/cobra"
)

var toml2jsonCmd = &cobra.Command{
	Use:   "toml2json [string or file]",
	Short: "Convert TOML to JSON format",
	Long: `Convert TOML to JSON format.

Input can be a string argument or piped from stdin. Use --tui flag to view results
in an interactive terminal interface.`,
	Example: `  # Convert TOML from stdin
  devtui toml2json < config.toml
  cat app.toml | devtui toml2json

  # Convert TOML string argument
  devtui toml2json '[package]\nname = "myapp"'

  # Output to file
  devtui toml2json < input.toml > output.json
  cat config.toml | devtui toml2json > data.json

  # Show results in interactive TUI
  devtui toml2json --tui < config.toml
  devtui toml2json -t < config.toml

  # Chain with other commands
  curl -s https://example.com/config.toml | devtui toml2json`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		data, err := input.ReadBytesFromArgsOrStdin(cmd, args)
		if err != nil {
			return err
		}

		if toml2jsonTUI {
			common := &ui.CommonModel{}

			model := root.NewPager("toml2json", common)
			err = model.SetContent(string(data))
			if err != nil {
				return err
			}

			return runProgram(model)
		}

		inputStr := string(data)
		result, err := converter.TOMLToJSON(inputStr)
		if err != nil {
			return cmderror.FormatParseError("toml2json", inputStr, err)
		}

		_, err = fmt.Fprintln(cmd.OutOrStdout(), result)
		return err
	},
}

var toml2jsonTUI bool

func init() {
	rootCmd.AddCommand(toml2jsonCmd)
	toml2jsonCmd.Flags().BoolVarP(&toml2jsonTUI, "tui", "t", false, "Show output in TUI")
}
