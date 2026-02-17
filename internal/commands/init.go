package commands

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/andrewmonson/git-witness/internal/protocol"
	"github.com/spf13/cobra"
)

// InitCmd returns the init command.
func InitCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Initialize git-witness in the current repository",
		Long: `Sets up git-witness session tracking and installs git hooks.

Creates .git/agent-sessions/ for active session storage and installs
a prepare-commit-msg hook to package evidence at commit time.`,
		RunE: runInit,
	}

	cmd.Flags().Bool("with-push", false, "Configure push refspec to include witness refs")

	return cmd
}

func runInit(cmd *cobra.Command, args []string) error {
	gitDir, err := findGitDir()
	if err != nil {
		return err
	}

	// Create session directory
	sessionDir := filepath.Join(gitDir, protocol.SessionDir)
	if err := os.MkdirAll(sessionDir, 0o755); err != nil {
		return fmt.Errorf("create sessions dir: %w", err)
	}

	fmt.Printf("Created %s/\n", sessionDir)

	// Check for existing prepare-commit-msg hook
	hookPath := filepath.Join(gitDir, "hooks", "prepare-commit-msg")
	if _, err := os.Stat(hookPath); err == nil {
		fmt.Println("Warning: prepare-commit-msg hook already exists, skipping hook install")
		fmt.Println("Add git-witness hook integration manually (see docs)")
	} else {
		if err := os.MkdirAll(filepath.Dir(hookPath), 0o755); err != nil {
			return fmt.Errorf("create hooks dir: %w", err)
		}
		hook := `#!/bin/sh
# git-witness: package evidence at commit time
if command -v git-witness >/dev/null 2>&1; then
    git-witness seal --auto --commit-msg "$1" 2>/dev/null || true
fi
`
		if err := os.WriteFile(hookPath, []byte(hook), 0o755); err != nil {
			return fmt.Errorf("write hook: %w", err)
		}
		fmt.Printf("Installed prepare-commit-msg hook at %s\n", hookPath)
	}

	// Configure push refspec if requested
	withPush, _ := cmd.Flags().GetBool("with-push")
	if withPush {
		pushCmd := exec.Command("git", "config", "--local", "--add",
			"remote.origin.push", "+refs/agent-witnesses/*:refs/agent-witnesses/*")
		pushCmd.Dir = filepath.Dir(gitDir)
		if err := pushCmd.Run(); err != nil {
			return fmt.Errorf("configure push refspec: %w", err)
		}
		fmt.Println("Configured push refspec for witness refs")
	}

	fmt.Println("\ngit-witness initialized. Start a session with: git witness start")
	return nil
}

// findGitDir locates the .git directory for the current repo.
func findGitDir() (string, error) {
	cmd := exec.Command("git", "rev-parse", "--git-dir")
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("not a git repository (or any parent): %w", err)
	}
	dir := strings.TrimSpace(string(out))
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", fmt.Errorf("resolve git dir: %w", err)
	}
	return abs, nil
}
