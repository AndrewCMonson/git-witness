package commands

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"
)

// LogCmd returns the log command.
func LogCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "log",
		Short: "Git log with witness metadata inline",
		Long: `Shows recent commits with witness attribution inline.

For witnessed commits, shows the session ID, provider, and model.
For non-witnessed commits, shows standard git log output.`,
		RunE: runLog,
	}

	cmd.Flags().IntP("count", "n", 10, "Number of commits to show")

	return cmd
}

func runLog(cmd *cobra.Command, args []string) error {
	count, _ := cmd.Flags().GetInt("count")

	// Get recent commits — use record separator to avoid body parsing issues
	logCmd := exec.Command("git", "log",
		fmt.Sprintf("-%d", count),
		"--format=%h|%s|%an|%ar%x00%B%x00",
	)
	out, err := logCmd.Output()
	if err != nil {
		return fmt.Errorf("git log: %w", err)
	}

	// Each entry ends with \x00\n, split on that boundary
	raw := strings.TrimRight(string(out), "\x00\n")
	entries := strings.Split(raw, "\x00\n")
	for _, entry := range entries {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}

		// Split on null byte: header \x00 body
		parts := strings.SplitN(entry, "\x00", 2)
		header := parts[0]
		body := ""
		if len(parts) > 1 {
			body = strings.TrimSpace(parts[1])
		}

		fields := strings.SplitN(header, "|", 4)
		if len(fields) < 4 {
			continue
		}

		shortSHA := fields[0]
		subject := fields[1]
		author := fields[2]
		ago := fields[3]

		sessionID := extractTrailer(body, "Agent-Session")
		provider := extractTrailer(body, "Agent-Provider")
		model := extractTrailer(body, "Agent-Model")

		if sessionID != "" {
			// Witnessed commit
			agentLabel := provider
			if model != "" {
				agentLabel = model
			}
			fmt.Printf("%s %s [%s] %s (%s)\n", shortSHA, subject, agentLabel, author, ago)
		} else {
			// Regular commit
			fmt.Printf("%s %s %s (%s)\n", shortSHA, subject, author, ago)
		}
	}

	return nil
}
