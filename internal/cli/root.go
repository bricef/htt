package cli

import (
	"fmt"

	"github.com/bricef/htt/internal/vars"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// RootCmd is the top level command for ht
var RootCmd = &cobra.Command{
	Use:   "htt",
	Short: "htt is a command line todo list manager and time tracker",
	// SilenceUsage stops Cobra from printing usage on every RunE error.
	// SilenceErrors lets main.go own the error format (❌ prefix).
	SilenceUsage:  true,
	SilenceErrors: true,
	// Runs before every subcommand; see update.go.
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		startUpdateCheck(cmd)
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println(cmd.Short)
		fmt.Println()
		return cmd.Usage()
	},
}

func init() {
	RootCmd.Version = version()
	// htt's one global flag, here with every other flag, so RootCmd
	// knows them all: minusAsDown steps over flags by them, and the
	// agent guide's test checks its command lines against them.
	RootCmd.PersistentFlags().Bool(vars.NoColorFlag, false, "Disable color output for coloured commands")
	_ = viper.BindPFlag(vars.NoColorFlag, RootCmd.PersistentFlags().Lookup(vars.NoColorFlag))
}

// Execute runs the command args names, the words after htt: main runs
// the command line through it, and the REPL each line. A bare - where
// todo's command goes is read as down first (minusAsDown), which cobra
// can't do itself.
func Execute(args []string) error {
	RootCmd.SetArgs(minusAsDown(args))
	return RootCmd.Execute()
}
