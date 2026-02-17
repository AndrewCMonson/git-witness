package commands

import (
	"fmt"
	"os"

	"github.com/andrewmonson/git-witness/internal/protocol"
	"github.com/andrewmonson/git-witness/internal/storage"
	"github.com/andrewmonson/git-witness/pkg/events"
	"github.com/spf13/cobra"
)

// SealCmd returns the seal command.
func SealCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "seal [session-id]",
		Short: "Seal a session and store evidence in git",
		Long: `Finalizes a witness session, computes evidence hashes, and stores
the manifest as a git object under refs/agent-witnesses/<session-id>.

This is called automatically by the prepare-commit-msg hook, or can
be run manually to seal a session without committing.`,
		Args: cobra.MaximumNArgs(1),
		RunE: runSeal,
	}

	cmd.Flags().Bool("auto", false, "Auto-mode: seal the most recent active session (used by hooks)")
	cmd.Flags().String("commit-msg", "", "Path to commit message file (used by hooks)")

	return cmd
}

func runSeal(cmd *cobra.Command, args []string) error {
	gitDir, err := findGitDir()
	if err != nil {
		return err
	}

	auto, _ := cmd.Flags().GetBool("auto")

	var sessionID string
	if len(args) > 0 {
		sessionID = args[0]
	} else if auto {
		sessions, err := protocol.ListSessions(gitDir)
		if err != nil {
			return fmt.Errorf("list sessions: %w", err)
		}
		if len(sessions) == 0 {
			return nil
		}
		sessionID = sessions[len(sessions)-1]
	} else {
		return fmt.Errorf("session ID required (or use --auto)")
	}

	manifest, err := protocol.Seal(gitDir, sessionID)
	if err != nil {
		return fmt.Errorf("seal session: %w", err)
	}

	if err := storage.StoreManifest(gitDir, manifest); err != nil {
		return fmt.Errorf("store manifest: %w", err)
	}

	commitMsg, _ := cmd.Flags().GetString("commit-msg")
	if commitMsg != "" {
		if err := appendTrailers(commitMsg, manifest); err != nil {
			return fmt.Errorf("append trailers: %w", err)
		}
	}

	if !auto {
		fmt.Printf("Session sealed: %s\n", sessionID)
		fmt.Printf("Events: %d\n", manifest.EventCount)
		fmt.Printf("Evidence hash: %s\n", manifest.EventsHash[:16])
		fmt.Printf("Stored at: %s\n", storage.RefName(sessionID))
	}

	return nil
}

func appendTrailers(path string, manifest *events.Manifest) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read commit message: %w", err)
	}

	msg := string(data)
	trailers := fmt.Sprintf("\nAgent-Session: %s\nAgent-Provider: %s",
		manifest.Session.ID, manifest.Session.Provider)
	if manifest.Session.Model != "" {
		trailers += fmt.Sprintf("\nAgent-Model: %s", manifest.Session.Model)
	}
	trailers += fmt.Sprintf("\nAgent-Trace: %s", storage.RefName(manifest.Session.ID))
	trailers += fmt.Sprintf("\nAgent-Evidence-Hash: sha256:%s", manifest.EventsHash[:16])

	return os.WriteFile(path, []byte(msg+trailers), 0o644)
}
