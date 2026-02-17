package commands

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/andrewmonson/git-witness/internal/protocol"
	"github.com/andrewmonson/git-witness/pkg/events"
	"github.com/spf13/cobra"
)

// ReplayCmd returns the replay command.
func ReplayCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "replay <session-id>",
		Short: "Step-by-step narrative playback of a session",
		Long: `Presents the session as a human-readable narrative with relative
timing, highlighting decisions, edits, and checkpoints.

More narrative than 'trace' — designed for understanding the flow
of an agent's work rather than inspecting individual events.`,
		Args: cobra.ExactArgs(1),
		RunE: runReplay,
	}

	cmd.Flags().Bool("brief", false, "Show decisions and edits only")
	cmd.Flags().Bool("json", false, "Output as JSON timeline")

	return cmd
}

type replayEntry struct {
	Offset  string `json:"offset"`
	Type    string `json:"type"`
	Summary string `json:"summary"`
	Detail  string `json:"detail,omitempty"`
}

func runReplay(cmd *cobra.Command, args []string) error {
	gitDir, err := findGitDir()
	if err != nil {
		return err
	}

	sessionID := args[0]
	brief, _ := cmd.Flags().GetBool("brief")
	jsonOutput, _ := cmd.Flags().GetBool("json")

	session, err := protocol.ReadSession(gitDir, sessionID)
	if err != nil {
		return fmt.Errorf("read session: %w", err)
	}

	evts, err := protocol.ReadEvents(gitDir, sessionID)
	if err != nil {
		return fmt.Errorf("read events: %w", err)
	}

	if len(evts) == 0 {
		fmt.Println("No events in session.")
		return nil
	}

	// Compute stats for header
	stats := protocol.ComputeStats(evts, session)

	if jsonOutput {
		entries := buildReplayEntries(evts, brief)
		data, _ := json.MarshalIndent(entries, "", "  ")
		fmt.Println(string(data))
		return nil
	}

	// Print header
	fmt.Printf("Session: %s (%s", sessionID, session.Provider)
	if session.Model != "" {
		fmt.Printf(" / %s", session.Model)
	}
	fmt.Println(")")
	if session.TaskDescription != "" {
		fmt.Printf("Task: %q\n", session.TaskDescription)
	}

	durationStr := "unknown"
	if stats.DurationSecs > 0 {
		durationStr = formatDuration(time.Duration(stats.DurationSecs * float64(time.Second)))
	}
	fmt.Printf("Duration: %s | Events: %d | Files: %d | Lines: +%d -%d\n",
		durationStr, len(evts), len(stats.FilesTouched), stats.LinesAdded, stats.LinesRemoved)
	fmt.Println()

	// Print timeline
	startTime := evts[0].Timestamp

	fmt.Printf("[+0:00] Started session\n")

	for _, evt := range evts {
		if brief && evt.Type != events.Decision && evt.Type != events.Edit && evt.Type != events.Checkpoint {
			continue
		}

		offset := formatOffset(evt.Timestamp.Sub(startTime))

		switch evt.Type {
		case events.Reasoning:
			fmt.Printf("[%s] %s\n", offset, evt.Summary)

		case events.ToolCall:
			if evt.Target != "" {
				fmt.Printf("[%s] %s %s\n", offset, evt.Summary, faint("("+evt.Target+")"))
			} else {
				fmt.Printf("[%s] %s\n", offset, evt.Summary)
			}

		case events.Decision:
			fmt.Printf("[%s] DECISION: %s\n", offset, evt.Summary)
			if len(evt.Alternatives) > 0 {
				fmt.Printf("        Rejected: %s\n", joinAlternatives(evt.Alternatives))
			}
			if evt.Rationale != "" {
				fmt.Printf("        Rationale: %s\n", evt.Rationale)
			}

		case events.Edit:
			detail := evt.Summary
			if evt.LinesChanged > 0 {
				detail += fmt.Sprintf(" (+%d lines)", evt.LinesChanged)
			}
			if evt.Target != "" {
				fmt.Printf("[%s] Edit %s: %s\n", offset, evt.Target, detail)
			} else {
				fmt.Printf("[%s] Edit: %s\n", offset, detail)
			}

		case events.Test:
			result := "PASS"
			if evt.Passed != nil && !*evt.Passed {
				result = "FAIL"
			}
			fmt.Printf("[%s] Tests: %s — %s\n", offset, result, evt.Summary)

		case events.Error:
			fmt.Printf("[%s] ERROR: %s\n", offset, evt.Summary)

		case events.Checkpoint:
			fmt.Printf("[%s] CHECKPOINT: %s\n", offset, evt.Summary)
		}
	}

	// Footer
	lastOffset := formatOffset(evts[len(evts)-1].Timestamp.Sub(startTime))
	fmt.Printf("[%s] Session sealed (%d events, %d files, +%d -%d lines)\n",
		lastOffset, len(evts), len(stats.FilesTouched), stats.LinesAdded, stats.LinesRemoved)

	return nil
}

func buildReplayEntries(evts []events.Event, brief bool) []replayEntry {
	if len(evts) == 0 {
		return nil
	}

	var entries []replayEntry
	startTime := evts[0].Timestamp

	for _, evt := range evts {
		if brief && evt.Type != events.Decision && evt.Type != events.Edit && evt.Type != events.Checkpoint {
			continue
		}
		entries = append(entries, replayEntry{
			Offset:  formatOffset(evt.Timestamp.Sub(startTime)),
			Type:    string(evt.Type),
			Summary: evt.Summary,
			Detail:  evt.Detail,
		})
	}

	return entries
}

func formatOffset(d time.Duration) string {
	mins := int(d.Minutes())
	secs := int(d.Seconds()) % 60
	return fmt.Sprintf("+%d:%02d", mins, secs)
}

func formatDuration(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%.0fs", d.Seconds())
	}
	mins := int(d.Minutes())
	secs := int(d.Seconds()) % 60
	return fmt.Sprintf("%dm %ds", mins, secs)
}

func faint(s string) string {
	return s // No color for now — add terminal color support later
}

func joinAlternatives(alts []string) string {
	if len(alts) == 0 {
		return ""
	}
	result := ""
	for i, a := range alts {
		if i > 0 {
			result += ", "
		}
		result += a
	}
	return result
}
