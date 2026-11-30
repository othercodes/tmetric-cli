package cmd

import (
	"os"

	"github.com/othercodes/tmetric-cli/internal/output"
	"github.com/othercodes/tmetric-cli/internal/tui"
	"github.com/spf13/cobra"
)

// uiOnTerminal asks the OS whether both ends are TTYs, and runTUI draws the
// UI; tests swap both out, since CI has no terminal.
var (
	uiOnTerminal = func() bool { return stdinIsTerminal() && output.IsTerminal(os.Stdout) }
	runTUI       = tui.Run
)

func newUICmd(flags *rootFlags) *cobra.Command {
	var newTimer bool
	cmd := &cobra.Command{
		Use:   "ui",
		Short: "Track time in an interactive terminal UI",
		Long: `ui shows the running timer, your entries by day and week, your projects and
reports, and starts, stops and edits time from the keyboard. Press ? in the UI
for every key.

--new opens straight on the new timer form and quits once the timer starts
(or on esc), which suits a key binding or an editor.`,
		Example: `  tmetric ui
  tmetric ui --new`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			// Never draw into a pipe or CI log: the UI needs a real terminal
			// on both ends.
			if !uiOnTerminal() {
				return usagef("tmetric ui needs an interactive terminal; use the other commands in scripts")
			}
			session, err := newSession(cmd.Context(), flags)
			if err != nil {
				return err
			}
			return runTUI(cmd.Context(), session, newTimer)
		},
	}
	cmd.Flags().BoolVar(&newTimer, "new", false, "open on the new timer form and quit once it is done")
	return cmd
}
