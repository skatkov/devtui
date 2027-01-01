package cmd

import (
	"cmp"
	"encoding/csv"
	"errors"
	"fmt"
	"strings"

	"github.com/skatkov/devtui/internal/cmderror"
	"github.com/skatkov/devtui/internal/csv2md"
	"github.com/skatkov/devtui/internal/input"
	"github.com/skatkov/devtui/internal/ui"
	"github.com/spf13/cobra"
)

// runPagerTUI loads content into a SimplePager and starts the TUI.
func runPagerTUI(cfg ui.PagerConfig, content string) error {
	model := ui.NewSimplePager(&ui.CommonModel{}, cfg)
	if err := model.SetContent(content); err != nil {
		return err
	}
	return runProgram(model)
}

type transformSpec struct {
	name              string
	short             string
	long              string
	inExt             string
	outExt            string
	sample            string
	emptyFormat       string
	tuiPager          *ui.PagerConfig
	noTrailingNewline bool
	transform         func(string) (string, error)
}

func newTransformCmd(spec transformSpec) *cobra.Command {
	var tuiFlag bool
	cmd := &cobra.Command{
		Use:   spec.name + " [string or file]",
		Short: spec.short,
		Long: cmp.Or(
			spec.long,
			spec.short+".\n\nInput can be a string argument, piped from stdin, or read from a file.",
		),
		Example: fmt.Sprintf(`  # %[1]s from stdin
  devtui %[2]s < input.%[3]s
  cat input.%[3]s | devtui %[2]s

  # %[1]s from string argument
  devtui %[2]s '%[4]s'

  # Output to file
  devtui %[2]s < input.%[3]s > output.%[5]s`, spec.short, spec.name, spec.inExt, spec.sample, spec.outExt),
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			data, err := input.ReadBytesFromArgsOrStdin(cmd, args)
			if err != nil {
				return err
			}

			inputStr := string(data)
			if tuiFlag {
				return runPagerTUI(*spec.tuiPager, inputStr)
			}
			if spec.emptyFormat != "" && len(data) == 0 {
				return errors.New("no input provided. Pipe " + spec.emptyFormat + " input to this command")
			}

			result, err := spec.transform(inputStr)
			if err != nil {
				return cmderror.FormatParseError(spec.name, inputStr, err)
			}

			if spec.noTrailingNewline {
				_, err = fmt.Fprint(cmd.OutOrStdout(), result)
				return err
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), result)
			return err
		},
	}
	if spec.tuiPager != nil {
		cmd.Flags().BoolVarP(&tuiFlag, "tui", "t", false, "Show output in TUI")
		cmd.Long += " Use --tui to view results in an interactive terminal interface."
		cmd.Example += fmt.Sprintf("\n\n  # Show results in interactive TUI\n  devtui %[1]s --tui < input.%[2]s\n  devtui %[1]s -t < input.%[2]s", spec.name, spec.inExt)
	}
	return cmd
}

func newDelimitedCmd(name, label, ext string, comma rune) *cobra.Command {
	var alignColumns bool
	var header string
	cmd := &cobra.Command{
		Use:   name + " [string or file]",
		Short: fmt.Sprintf("Convert %s to Markdown table format", label),
		Long: fmt.Sprintf(`Convert %s to Markdown table format for documentation.

Input can be piped from stdin or read from a file. Use --align to align column widths
and --header to add a main heading (h1) to the output.`, label),
		Example: fmt.Sprintf(`  # Convert %[1]s from stdin
  devtui %[2]s < example.%[3]s
  cat data.%[3]s | devtui %[2]s

  # Output to file
  devtui %[2]s < input.%[3]s > output.md
  cat data.%[3]s | devtui %[2]s > table.md

  # Add main header to output
  devtui %[2]s --header "User Data" < users.%[3]s
  devtui %[2]s -t "Sales Report" < sales.%[3]s

  # Align column widths for better readability
  devtui %[2]s --align < data.%[3]s
  devtui %[2]s -a < data.%[3]s

  # Combine options
  devtui %[2]s --header "Results" --align < data.%[3]s
  devtui %[2]s -t "Results" -a < data.%[3]s`, label, name, ext),
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			data, err := input.ReadBytesFromArgsOrStdin(cmd, args)
			if err != nil {
				return err
			}

			inputStr := string(data)
			reader := csv.NewReader(strings.NewReader(inputStr))
			reader.Comma = comma
			records, err := reader.ReadAll()
			if err != nil {
				return cmderror.FormatParseError(name, inputStr, err)
			}

			for _, row := range csv2md.Convert(header, records, alignColumns) {
				if _, err := fmt.Fprintln(cmd.OutOrStdout(), row); err != nil {
					return err
				}
			}
			return nil
		},
	}
	cmd.Flags().BoolVarP(&alignColumns, "align", "a", false, "align columns width")
	cmd.Flags().StringVarP(&header, "header", "t", "", "add main header (h1) to result")
	return cmd
}

func init() {
	for _, spec := range transformSpecs {
		rootCmd.AddCommand(newTransformCmd(spec))
	}
	rootCmd.AddCommand(newDelimitedCmd("csv2md", "CSV", "csv", ','))
	rootCmd.AddCommand(newDelimitedCmd("tsv2md", "TSV", "tsv", '\t'))
}
