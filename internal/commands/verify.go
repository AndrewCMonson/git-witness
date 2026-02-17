package commands

import (
	"encoding/json"
	"fmt"

	"github.com/andrewmonson/git-witness/internal/protocol"
	"github.com/andrewmonson/git-witness/internal/storage"
	"github.com/spf13/cobra"
)

// VerifyCmd returns the verify command.
func VerifyCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "verify <session-id>",
		Short: "Verify the integrity of a witness session",
		Long: `Checks that the evidence trail for a session has not been tampered with.

Level 1 (content-addressed): Recomputes the SHA-256 hash of the events
file and compares it to the hash recorded in the manifest.

Level 2 (signed): Additionally verifies the cryptographic signature
on the manifest. (Not yet implemented.)`,
		Args: cobra.ExactArgs(1),
		RunE: runVerify,
	}

	cmd.Flags().Bool("json", false, "Output as JSON")

	return cmd
}

type verifyResult struct {
	SessionID    string `json:"session_id"`
	Level        int    `json:"level"`
	Valid        bool   `json:"valid"`
	ExpectedHash string `json:"expected_hash"`
	ActualHash   string `json:"actual_hash"`
	Message      string `json:"message"`
}

func runVerify(cmd *cobra.Command, args []string) error {
	gitDir, err := findGitDir()
	if err != nil {
		return err
	}

	sessionID := args[0]
	jsonOutput, _ := cmd.Flags().GetBool("json")

	// Read the sealed manifest
	manifest, err := storage.ReadManifestFromRef(gitDir, sessionID)
	if err != nil {
		return fmt.Errorf("read manifest: %w", err)
	}

	// Recompute hash from events on disk
	actualHash, err := protocol.HashEvents(gitDir, sessionID)
	if err != nil {
		return fmt.Errorf("hash events: %w", err)
	}

	result := verifyResult{
		SessionID:    sessionID,
		Level:        1,
		ExpectedHash: manifest.EventsHash,
		ActualHash:   actualHash,
		Valid:        manifest.EventsHash == actualHash,
	}

	if result.Valid {
		result.Message = "Level 1 verification passed: evidence hash matches manifest"
	} else {
		result.Message = "VERIFICATION FAILED: evidence hash does not match manifest (possible tampering)"
	}

	if jsonOutput {
		data, _ := json.MarshalIndent(result, "", "  ")
		fmt.Println(string(data))
	} else {
		if result.Valid {
			fmt.Printf("PASS  %s\n", sessionID)
			fmt.Printf("  Level 1 (content-addressed): evidence hash matches\n")
			fmt.Printf("  Hash: sha256:%s\n", result.ActualHash[:16])
		} else {
			fmt.Printf("FAIL  %s\n", sessionID)
			fmt.Printf("  Level 1 (content-addressed): HASH MISMATCH\n")
			fmt.Printf("  Expected: sha256:%s\n", result.ExpectedHash[:16])
			fmt.Printf("  Actual:   sha256:%s\n", result.ActualHash[:16])
		}
	}

	if !result.Valid {
		return fmt.Errorf("verification failed")
	}

	return nil
}
