package commands

import (
	"fmt"
	"time"

	"github.com/andrewmonson/git-witness/internal/protocol"
	"github.com/andrewmonson/git-witness/pkg/events"
	"github.com/spf13/cobra"
)

// EmitCmd returns the emit command.
func EmitCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "emit",
		Short: "Emit an event to the active session",
		Long: `Records a single evidence event to the active witness session.

Events are appended to the session's events.jsonl file. Each event has
a type and summary (required), with optional detail for verbose mode.

Event types: reasoning, tool_call, decision, edit, test, error, checkpoint`,
		RunE: runEmit,
	}

	cmd.Flags().String("session", "", "Session ID (required)")
	cmd.Flags().StringP("type", "t", "reasoning", "Event type")
	cmd.Flags().StringP("summary", "s", "", "Event summary (required)")
	cmd.Flags().StringP("detail", "d", "", "Verbose detail (optional)")
	cmd.Flags().String("tool", "", "Tool name (for tool_call events)")
	cmd.Flags().String("target", "", "Target file or resource")
	cmd.Flags().StringSlice("alternatives", nil, "Alternatives considered (for decision events)")
	cmd.Flags().String("rationale", "", "Rationale for decision")
	cmd.Flags().Int("lines-changed", 0, "Lines changed (for edit events)")
	cmd.Flags().Int64("duration", 0, "Duration in milliseconds")
	cmd.Flags().Bool("passed", false, "Test passed (for test events)")
	cmd.Flags().Bool("failed", false, "Test failed (for test events)")

	_ = cmd.MarkFlagRequired("session")
	_ = cmd.MarkFlagRequired("summary")

	return cmd
}

func runEmit(cmd *cobra.Command, args []string) error {
	gitDir, err := findGitDir()
	if err != nil {
		return err
	}

	sessionID, _ := cmd.Flags().GetString("session")
	eventType, _ := cmd.Flags().GetString("type")
	summary, _ := cmd.Flags().GetString("summary")
	detail, _ := cmd.Flags().GetString("detail")
	tool, _ := cmd.Flags().GetString("tool")
	target, _ := cmd.Flags().GetString("target")
	alts, _ := cmd.Flags().GetStringSlice("alternatives")
	rationale, _ := cmd.Flags().GetString("rationale")
	linesChanged, _ := cmd.Flags().GetInt("lines-changed")
	duration, _ := cmd.Flags().GetInt64("duration")

	passed, _ := cmd.Flags().GetBool("passed")
	failed, _ := cmd.Flags().GetBool("failed")

	event := events.Event{
		Timestamp:    time.Now().UTC(),
		Type:         events.Type(eventType),
		Summary:      summary,
		Detail:       detail,
		Tool:         tool,
		Target:       target,
		Alternatives: alts,
		Rationale:    rationale,
		LinesChanged: linesChanged,
		DurationMs:   duration,
	}

	if passed || failed {
		v := passed
		event.Passed = &v
	}

	if err := protocol.AppendEvent(gitDir, sessionID, event); err != nil {
		return fmt.Errorf("emit event: %w", err)
	}

	return nil
}
