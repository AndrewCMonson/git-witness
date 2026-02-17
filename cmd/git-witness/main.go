package main

import (
	"fmt"
	"os"

	"github.com/andrewmonson/git-witness/internal/commands"
	"github.com/spf13/cobra"
)

// Set by goreleaser ldflags
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	root := &cobra.Command{
		Use:   "git-witness",
		Short: "Tamper-evident evidence trails for AI agent commits",
		Long: `git-witness attaches cryptographically verifiable reasoning and evidence
trails to commits produced by AI coding agents.

Agents work in branches and produce normal commits. Humans review via
normal diffs and PRs. git-witness adds the "why + evidence" layer on top.

Install as a git porcelain extension: git witness <command>`,
		Version: fmt.Sprintf("%s (commit: %s, built: %s)", version, commit, date),
		CompletionOptions: cobra.CompletionOptions{
			HiddenDefaultCmd: true,
		},
	}

	root.AddCommand(commands.InitCmd())
	root.AddCommand(commands.StartCmd())
	root.AddCommand(commands.EmitCmd())
	root.AddCommand(commands.SealCmd())
	root.AddCommand(commands.ExplainCmd())
	root.AddCommand(commands.TraceCmd())
	root.AddCommand(commands.ListCmd())
	root.AddCommand(commands.VerifyCmd())
	root.AddCommand(commands.AdapterCmd())
	root.AddCommand(commands.BlameCmd())
	root.AddCommand(commands.ReplayCmd())
	root.AddCommand(commands.StatsCmd())
	root.AddCommand(commands.LogCmd())
	root.AddCommand(commands.PushCmd())

	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
