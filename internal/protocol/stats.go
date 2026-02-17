package protocol

import (
	"github.com/andrewmonson/git-witness/pkg/events"
)

// ComputeStats aggregates event data into a ManifestSummary.
func ComputeStats(evts []events.Event, session *events.Session) *events.ManifestSummary {
	stats := &events.ManifestSummary{}
	filesMap := make(map[string]bool)

	for _, evt := range evts {
		switch evt.Type {
		case events.Reasoning:
			stats.ReasoningCount++
		case events.ToolCall:
			stats.ToolCalls++
		case events.Decision:
			stats.Decisions++
		case events.Edit:
			stats.Edits++
			if evt.Target != "" {
				filesMap[evt.Target] = true
			}
			// Compute lines from hunks if available
			if len(evt.Hunks) > 0 {
				for _, h := range evt.Hunks {
					switch h.HunkType {
					case "add":
						stats.LinesAdded += h.Count
					case "modify":
						stats.LinesAdded += h.Count
						stats.LinesRemoved += h.Count
					case "delete":
						stats.LinesRemoved += h.Count
					}
				}
			} else if evt.LinesChanged > 0 {
				// Fallback: treat lines_changed as lines added
				stats.LinesAdded += evt.LinesChanged
			}
		case events.Test:
			stats.Tests++
		case events.Error:
			stats.Errors++
		case events.Checkpoint:
			stats.Checkpoints++
		}
	}

	for f := range filesMap {
		stats.FilesTouched = append(stats.FilesTouched, f)
	}

	// Duration from session timing
	if !session.EndedAt.IsZero() && !session.StartedAt.IsZero() {
		stats.DurationSecs = session.EndedAt.Sub(session.StartedAt).Seconds()
	} else if len(evts) >= 2 {
		// Estimate from first to last event
		stats.DurationSecs = evts[len(evts)-1].Timestamp.Sub(evts[0].Timestamp).Seconds()
	}

	return stats
}
