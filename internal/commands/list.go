package commands

import (
	"encoding/json"
	"fmt"

	"github.com/andrewmonson/git-witness/internal/protocol"
	"github.com/andrewmonson/git-witness/internal/storage"
	"github.com/spf13/cobra"
)

// ListCmd returns the list command.
func ListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List witness sessions",
		Long: `Shows all witness sessions — both active (in .git/agent-sessions/)
and sealed (in refs/agent-witnesses/).`,
		RunE: runList,
	}

	cmd.Flags().Bool("json", false, "Output as JSON")
	cmd.Flags().Bool("sealed", false, "Only show sealed sessions")
	cmd.Flags().Bool("active", false, "Only show active sessions")

	return cmd
}

type sessionEntry struct {
	ID       string `json:"id"`
	Status   string `json:"status"`
	Provider string `json:"provider,omitempty"`
	Branch   string `json:"branch,omitempty"`
	Events   int    `json:"events,omitempty"`
}

func runList(cmd *cobra.Command, args []string) error {
	gitDir, err := findGitDir()
	if err != nil {
		return err
	}

	jsonOutput, _ := cmd.Flags().GetBool("json")
	sealedOnly, _ := cmd.Flags().GetBool("sealed")
	activeOnly, _ := cmd.Flags().GetBool("active")

	var entries []sessionEntry

	// Active sessions
	if !sealedOnly {
		active, err := protocol.ListSessions(gitDir)
		if err != nil {
			return fmt.Errorf("list active sessions: %w", err)
		}
		for _, id := range active {
			entry := sessionEntry{ID: id, Status: "active"}
			session, err := protocol.ReadSession(gitDir, id)
			if err == nil {
				entry.Provider = session.Provider
				entry.Branch = session.Branch
			}
			evts, err := protocol.ReadEvents(gitDir, id)
			if err == nil {
				entry.Events = len(evts)
			}
			entries = append(entries, entry)
		}
	}

	// Sealed sessions
	if !activeOnly {
		sealed, err := storage.ListRefs(gitDir)
		if err != nil {
			return fmt.Errorf("list sealed sessions: %w", err)
		}
		for _, id := range sealed {
			entry := sessionEntry{ID: id, Status: "sealed"}
			manifest, err := storage.ReadManifestFromRef(gitDir, id)
			if err == nil {
				entry.Provider = manifest.Session.Provider
				entry.Branch = manifest.Session.Branch
				entry.Events = manifest.EventCount
			}
			entries = append(entries, entry)
		}
	}

	if jsonOutput {
		data, _ := json.MarshalIndent(entries, "", "  ")
		fmt.Println(string(data))
		return nil
	}

	if len(entries) == 0 {
		fmt.Println("No witness sessions found.")
		return nil
	}

	fmt.Printf("%-40s %-8s %-14s %-30s %s\n", "SESSION", "STATUS", "PROVIDER", "BRANCH", "EVENTS")
	for _, e := range entries {
		fmt.Printf("%-40s %-8s %-14s %-30s %d\n", e.ID, e.Status, e.Provider, e.Branch, e.Events)
	}

	return nil
}
