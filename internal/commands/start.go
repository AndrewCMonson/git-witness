package commands

import (
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/andrewmonson/git-witness/internal/protocol"
	"github.com/andrewmonson/git-witness/pkg/events"
	"github.com/spf13/cobra"
)

// StartCmd returns the start command.
func StartCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "start",
		Short: "Start a new witness session",
		Long: `Creates a new witness session for the current branch.

Events emitted during this session are recorded to .git/agent-sessions/<id>/events.jsonl.
The session is sealed automatically at commit time, or manually with 'git witness seal'.`,
		RunE: runStart,
	}

	cmd.Flags().StringP("provider", "p", "generic", "Agent provider (claude-code, cursor, codex, generic)")
	cmd.Flags().StringP("model", "m", "", "AI model identifier (e.g., claude-opus-4-6)")
	cmd.Flags().StringP("agent", "a", "", "Agent identifier")
	cmd.Flags().StringP("task", "t", "", "Task description")

	return cmd
}

func runStart(cmd *cobra.Command, args []string) error {
	gitDir, err := findGitDir()
	if err != nil {
		return err
	}

	provider, _ := cmd.Flags().GetString("provider")
	model, _ := cmd.Flags().GetString("model")
	agent, _ := cmd.Flags().GetString("agent")
	task, _ := cmd.Flags().GetString("task")

	branch, err := currentBranch()
	if err != nil {
		return fmt.Errorf("get current branch: %w", err)
	}

	now := time.Now().UTC()
	sessionID := fmt.Sprintf("%s-%s", now.Format("2006-01-02"), generateShortID())

	session := events.Session{
		ID:              sessionID,
		ProtocolVersion: events.Version,
		Provider:        provider,
		Model:           model,
		Agent:           agent,
		Branch:          branch,
		StartedAt:       now,
		TaskDescription: task,
	}

	if err := protocol.Create(gitDir, session); err != nil {
		return fmt.Errorf("create session: %w", err)
	}

	fmt.Printf("Session started: %s\n", sessionID)
	fmt.Printf("Branch: %s\n", branch)
	if task != "" {
		fmt.Printf("Task: %s\n", task)
	}
	fmt.Printf("\nEmit events with: git witness emit --session %s -t reasoning -s \"your summary\"\n", sessionID)

	return nil
}

func currentBranch() (string, error) {
	cmd := exec.Command("git", "rev-parse", "--abbrev-ref", "HEAD")
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// generateShortID creates a short unique identifier from the current time.
func generateShortID() string {
	now := time.Now().UnixNano()
	const chars = "0123456789abcdef"
	id := make([]byte, 8)
	for i := range id {
		id[i] = chars[(now>>uint(i*4))&0xf]
	}
	return string(id)
}
