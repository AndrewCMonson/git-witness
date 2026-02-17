package commands

import (
	"fmt"
	"os/exec"

	"github.com/andrewmonson/git-witness/internal/storage"
	"github.com/spf13/cobra"
)

// PushCmd returns the push command.
func PushCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "push",
		Short: "Push witness refs to remote",
		Long: `Pushes all witness refs (refs/agent-witnesses/*) to the remote.

This is an explicit opt-in action. By default, witness refs are NOT
pushed with regular 'git push'. Use this command or configure
push refspecs with 'git witness init --with-push'.`,
		RunE: runPush,
	}

	cmd.Flags().StringP("remote", "r", "origin", "Remote to push to")
	cmd.Flags().Bool("dry-run", false, "Show what would be pushed without pushing")

	return cmd
}

func runPush(cmd *cobra.Command, args []string) error {
	gitDir, err := findGitDir()
	if err != nil {
		return err
	}

	remote, _ := cmd.Flags().GetString("remote")
	dryRun, _ := cmd.Flags().GetBool("dry-run")

	// List what we have
	refs, err := storage.ListRefs(gitDir)
	if err != nil {
		return fmt.Errorf("list refs: %w", err)
	}

	if len(refs) == 0 {
		fmt.Println("No sealed witness sessions to push.")
		return nil
	}

	if dryRun {
		fmt.Printf("Would push %d witness refs to %s:\n", len(refs), remote)
		for _, ref := range refs {
			fmt.Printf("  %s\n", storage.RefName(ref))
		}
		return nil
	}

	// Push the refs
	refspec := fmt.Sprintf("+%s/*:%s/*", storage.RefPrefix, storage.RefPrefix)
	pushCmd := exec.Command("git", "push", remote, refspec)
	pushCmd.Stdout = cmd.OutOrStdout()
	pushCmd.Stderr = cmd.ErrOrStderr()

	if err := pushCmd.Run(); err != nil {
		return fmt.Errorf("push failed: %w", err)
	}

	fmt.Printf("Pushed %d witness refs to %s\n", len(refs), remote)
	return nil
}
