package cli

import (
	"fmt"

	"github.com/bricef/htt/docs"
	"github.com/spf13/cobra"
)

// AgentsTopic is htt help agents: the guide for LLM agents and scripts
// that drive htt's commands, docs/agents.md, embedded (docs.Agents). It
// is a help topic, a command that doesn't run, and its help is the
// guide as it is, without cobra's usage around it, so it prints exactly
// the file.
var AgentsTopic = &cobra.Command{
	Use:   "agents",
	Short: "How LLM agents and scripts should read and change your tasks",
	Long:  docs.Agents,
}

func init() {
	AgentsTopic.SetHelpFunc(func(cmd *cobra.Command, _ []string) {
		_, _ = fmt.Fprint(cmd.OutOrStdout(), docs.Agents) // a pipe closed early; help has nowhere to say so
	})
	RootCmd.AddCommand(AgentsTopic)
}
