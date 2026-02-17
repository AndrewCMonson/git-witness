package commands

import (
	"encoding/json"
	"fmt"

	"github.com/andrewmonson/git-witness/internal/protocol"
	"github.com/andrewmonson/git-witness/pkg/events"
	"github.com/spf13/cobra"
)

// TraceCmd returns the trace command.
func TraceCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "trace <session-id>",
		Short: "Show the full event timeline for a session",
		Long: `Displays every event in a witness session chronologically.

By default shows summarized output (event type + summary).
Use --verbose for full detail including tool output and reasoning.`,
		Args: cobra.ExactArgs(1),
		RunE: runTrace,
	}

	cmd.Flags().BoolP("verbose", "v", false, "Show full detail for all events")
	cmd.Flags().Bool("json", false, "Output as JSON")
	cmd.Flags().StringP("filter", "f", "", "Filter by event type (reasoning, tool_call, decision, edit, test, error)")

	return cmd
}

func runTrace(cmd *cobra.Command, args []string) error {
	gitDir, err := findGitDir()
	if err != nil {
		return err
	}

	sessionID := args[0]
	verbose, _ := cmd.Flags().GetBool("verbose")
	jsonOutput, _ := cmd.Flags().GetBool("json")
	filter, _ := cmd.Flags().GetString("filter")

	evts, err := protocol.ReadEvents(gitDir, sessionID)
	if err != nil {
		return fmt.Errorf("read events: %w", err)
	}

	// Apply filter
	if filter != "" {
		var filtered []events.Event
		for _, e := range evts {
			if string(e.Type) == filter {
				filtered = append(filtered, e)
			}
		}
		evts = filtered
	}

	if jsonOutput {
		data, _ := json.MarshalIndent(evts, "", "  ")
		fmt.Println(string(data))
		return nil
	}

	if len(evts) == 0 {
		fmt.Println("No events found.")
		return nil
	}

	for i, e := range evts {
		ts := e.Timestamp.Format("15:04:05")
		fmt.Printf("[%s] %s: %s\n", ts, typeIcon(e.Type), e.Summary)

		if verbose && e.Detail != "" {
			fmt.Printf("         %s\n", e.Detail)
		}
		if verbose && e.Tool != "" {
			fmt.Printf("         tool: %s", e.Tool)
			if e.Target != "" {
				fmt.Printf(" → %s", e.Target)
			}
			fmt.Println()
		}
		if verbose && len(e.Alternatives) > 0 {
			fmt.Printf("         alternatives: %v\n", e.Alternatives)
			if e.Rationale != "" {
				fmt.Printf("         rationale: %s\n", e.Rationale)
			}
		}
		if i < len(evts)-1 {
			if verbose {
				fmt.Println()
			}
		}
	}

	fmt.Printf("\n%d events total\n", len(evts))
	return nil
}

func typeIcon(t events.Type) string {
	switch t {
	case events.Reasoning:
		return "think"
	case events.ToolCall:
		return "tool "
	case events.Decision:
		return "decide"
	case events.Edit:
		return "edit "
	case events.Test:
		return "test "
	case events.Error:
		return "error"
	case events.Checkpoint:
		return "check"
	default:
		return string(t)
	}
}
