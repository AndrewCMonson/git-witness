package commands

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"

	"github.com/andrewmonson/git-witness/internal/storage"
	"github.com/andrewmonson/git-witness/pkg/events"
	"github.com/spf13/cobra"
)

// ExplainCmd returns the explain command.
func ExplainCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "explain <commit>",
		Short: "Show the reasoning behind an agent commit",
		Long: `Reads the witness trailers from a commit and displays the agent's
reasoning, decisions, and evidence trail in a human-readable format.

By default shows summarized output. Use --verbose for full detail.`,
		Args: cobra.ExactArgs(1),
		RunE: runExplain,
	}

	cmd.Flags().BoolP("verbose", "v", false, "Show full detail for all events")
	cmd.Flags().Bool("json", false, "Output as JSON")

	return cmd
}

func runExplain(cmd *cobra.Command, args []string) error {
	gitDir, err := findGitDir()
	if err != nil {
		return err
	}

	commitRef := args[0]
	verbose, _ := cmd.Flags().GetBool("verbose")
	jsonOutput, _ := cmd.Flags().GetBool("json")

	// Read commit message to find session trailer
	commitMsg, err := getCommitMessage(commitRef)
	if err != nil {
		return fmt.Errorf("read commit: %w", err)
	}

	sessionID := extractTrailer(commitMsg, "Agent-Session")
	if sessionID == "" {
		return fmt.Errorf("commit %s has no Agent-Session trailer (not a witnessed commit)", commitRef)
	}

	manifest, err := storage.ReadManifestFromRef(gitDir, sessionID)
	if err != nil {
		return fmt.Errorf("read witness data: %w", err)
	}

	if jsonOutput {
		data, _ := json.MarshalIndent(manifest, "", "  ")
		fmt.Println(string(data))
		return nil
	}

	// Human-readable output
	printExplanation(manifest, verbose)
	return nil
}

func printExplanation(m *events.Manifest, verbose bool) {
	fmt.Printf("Session:  %s\n", m.Session.ID)
	fmt.Printf("Provider: %s\n", m.Session.Provider)
	if m.Session.Model != "" {
		fmt.Printf("Model:    %s\n", m.Session.Model)
	}
	if m.Session.TaskDescription != "" {
		fmt.Printf("Task:     %s\n", m.Session.TaskDescription)
	}
	fmt.Printf("Events:   %d\n", m.EventCount)
	fmt.Printf("Evidence: sha256:%s\n", m.EventsHash[:16])
	fmt.Println()

	if m.Stats != nil {
		fmt.Printf("Lines:    +%d -%d\n", m.Stats.LinesAdded, m.Stats.LinesRemoved)
		if len(m.Stats.FilesTouched) > 0 {
			fmt.Println("\nFiles touched:")
			for _, f := range m.Stats.FilesTouched {
				fmt.Printf("  %s\n", f)
			}
		}
		fmt.Println()
	} else if len(m.FilesTouched) > 0 {
		fmt.Println("Files touched:")
		for _, f := range m.FilesTouched {
			fmt.Printf("  %s\n", f)
		}
		fmt.Println()
	}

	_ = verbose // TODO: read full events from session dir for verbose output
}

func getCommitMessage(ref string) (string, error) {
	cmd := exec.Command("git", "log", "-1", "--format=%B", ref)
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func extractTrailer(msg, key string) string {
	for _, line := range strings.Split(msg, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, key+": ") {
			return strings.TrimPrefix(line, key+": ")
		}
	}
	return ""
}
