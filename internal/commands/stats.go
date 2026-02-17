package commands

import (
	"encoding/json"
	"fmt"

	"github.com/andrewmonson/git-witness/internal/protocol"
	"github.com/andrewmonson/git-witness/internal/storage"
	"github.com/spf13/cobra"
)

// StatsCmd returns the stats command.
func StatsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "stats",
		Short: "Show attribution summary across sessions",
		Long: `Aggregates attribution data across all witness sessions,
showing lines authored by agents vs humans, broken down by model.`,
		RunE: runStats,
	}

	cmd.Flags().Bool("json", false, "Output as JSON")
	cmd.Flags().Bool("author", false, "Break down by agent/model")

	return cmd
}

type statsResult struct {
	TotalSessions   int            `json:"total_sessions"`
	SealedSessions  int            `json:"sealed_sessions"`
	ActiveSessions  int            `json:"active_sessions"`
	TotalEvents     int            `json:"total_events"`
	TotalDecisions  int            `json:"total_decisions"`
	TotalLinesAdded int            `json:"total_lines_added"`
	TotalFilesCount int            `json:"total_files_touched"`
	ByModel         map[string]int `json:"by_model,omitempty"`
	ByProvider      map[string]int `json:"by_provider,omitempty"`
}

func runStats(cmd *cobra.Command, args []string) error {
	gitDir, err := findGitDir()
	if err != nil {
		return err
	}

	jsonOutput, _ := cmd.Flags().GetBool("json")
	byAuthor, _ := cmd.Flags().GetBool("author")

	result := statsResult{
		ByModel:    make(map[string]int),
		ByProvider: make(map[string]int),
	}

	allFiles := make(map[string]bool)

	// Count active sessions
	active, err := protocol.ListSessions(gitDir)
	if err == nil {
		result.ActiveSessions = len(active)
		for _, id := range active {
			evts, err := protocol.ReadEvents(gitDir, id)
			if err == nil {
				result.TotalEvents += len(evts)
			}
			session, err := protocol.ReadSession(gitDir, id)
			if err == nil && session.Model != "" {
				result.ByModel[session.Model] += 0 // just register it
				result.ByProvider[session.Provider] += 0
			}
		}
	}

	// Aggregate sealed sessions
	sealed, err := storage.ListRefs(gitDir)
	if err == nil {
		result.SealedSessions = len(sealed)
		for _, id := range sealed {
			manifest, err := storage.ReadManifestFromRef(gitDir, id)
			if err != nil {
				continue
			}
			result.TotalEvents += manifest.EventCount

			if manifest.Stats != nil {
				result.TotalDecisions += manifest.Stats.Decisions
				result.TotalLinesAdded += manifest.Stats.LinesAdded
				for _, f := range manifest.Stats.FilesTouched {
					allFiles[f] = true
				}
			}

			model := manifest.Session.Model
			if model == "" {
				model = "unknown"
			}
			result.ByModel[model] += manifest.Stats.LinesAdded
			result.ByProvider[manifest.Session.Provider] += manifest.Stats.LinesAdded
		}
	}

	result.TotalSessions = result.ActiveSessions + result.SealedSessions
	result.TotalFilesCount = len(allFiles)

	if jsonOutput {
		data, _ := json.MarshalIndent(result, "", "  ")
		fmt.Println(string(data))
		return nil
	}

	// Human-readable
	fmt.Printf("Sessions: %d total (%d sealed, %d active)\n",
		result.TotalSessions, result.SealedSessions, result.ActiveSessions)
	fmt.Printf("Events: %d total\n", result.TotalEvents)
	fmt.Printf("Decisions recorded: %d\n", result.TotalDecisions)
	fmt.Printf("Agent-authored lines: %d\n", result.TotalLinesAdded)
	fmt.Printf("Files touched: %d\n", result.TotalFilesCount)

	if byAuthor && len(result.ByModel) > 0 {
		fmt.Println("\nBy model:")
		for model, lines := range result.ByModel {
			fmt.Printf("  %-30s %d lines\n", model, lines)
		}
		fmt.Println("\nBy provider:")
		for provider, lines := range result.ByProvider {
			fmt.Printf("  %-30s %d lines\n", provider, lines)
		}
	}

	return nil
}
