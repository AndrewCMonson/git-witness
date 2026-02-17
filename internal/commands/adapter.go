package commands

import (
	"fmt"

	"github.com/spf13/cobra"
)

// AdapterCmd returns the adapter command group.
func AdapterCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "adapter",
		Short: "Manage provider adapters",
		Long: `Install, list, and manage adapters for different AI coding providers.

Adapters translate provider-specific hook events into the git-witness
event protocol. Each adapter knows how to capture evidence from its
provider (Claude Code hooks, Cursor hooks, Codex conventions, etc.).`,
	}

	cmd.AddCommand(adapterListCmd())
	cmd.AddCommand(adapterInstallCmd())

	return cmd
}

func adapterListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List available and installed adapters",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println("Available adapters:")
			fmt.Println()
			fmt.Printf("  %-14s %s\n", "claude-code", "Claude Code hooks (post-tool-use event capture)")
			fmt.Printf("  %-14s %s\n", "cursor", "Cursor IDE hooks (post-generation capture)")
			fmt.Printf("  %-14s %s\n", "codex", "OpenAI Codex (filesystem convention capture)")
			fmt.Printf("  %-14s %s\n", "generic", "Generic adapter (prepare-commit-msg prompt)")
			fmt.Println()
			fmt.Println("Install with: git witness adapter install <name>")
			return nil
		},
	}
}

func adapterInstallCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "install <adapter>",
		Short: "Install a provider adapter",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			adapter := args[0]
			switch adapter {
			case "claude-code":
				fmt.Println("Claude Code adapter")
				fmt.Println("  Installs hooks that emit witness events on tool use.")
				fmt.Println("  Status: planned (not yet implemented)")
			case "cursor":
				fmt.Println("Cursor adapter")
				fmt.Println("  Installs hooks.json entries for post-generation capture.")
				fmt.Println("  Status: planned (not yet implemented)")
			case "codex":
				fmt.Println("Codex adapter")
				fmt.Println("  Watches for Codex agent output files and translates to events.")
				fmt.Println("  Status: planned (not yet implemented)")
			case "generic":
				fmt.Println("Generic adapter installed.")
				fmt.Println("  Uses prepare-commit-msg hook to capture evidence.")
				fmt.Println("  Agents should emit JSONL to .git/agent-sessions/<id>/events.jsonl")
			default:
				return fmt.Errorf("unknown adapter: %s (available: claude-code, cursor, codex, generic)", adapter)
			}
			return nil
		},
	}
}
