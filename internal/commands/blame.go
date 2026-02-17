package commands

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"
	"strings"

	"github.com/andrewmonson/git-witness/internal/protocol"
	"github.com/andrewmonson/git-witness/internal/storage"
	"github.com/andrewmonson/git-witness/pkg/events"
	"github.com/spf13/cobra"
)

// BlameCmd returns the blame command.
func BlameCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "blame <file>",
		Short: "Show line-level agent vs human attribution",
		Long: `Cross-references git blame with witness edit events to show
which lines were written by AI agents and which by humans.

For each line, shows the commit, author attribution (agent model
or "human"), and the line content.`,
		Args: cobra.ExactArgs(1),
		RunE: runBlame,
	}

	cmd.Flags().StringP("lines", "L", "", "Line range (e.g., 15,20)")
	cmd.Flags().Bool("json", false, "Output as JSON")
	cmd.Flags().Bool("stats", false, "Show summary stats only")

	return cmd
}

type blameLine struct {
	Line       int    `json:"line"`
	Commit     string `json:"commit"`
	Author     string `json:"author"`
	AuthorType string `json:"author_type"` // "agent" or "human"
	Model      string `json:"model,omitempty"`
	SessionID  string `json:"session_id,omitempty"`
	Content    string `json:"content"`
}

func runBlame(cmd *cobra.Command, args []string) error {
	gitDir, err := findGitDir()
	if err != nil {
		return err
	}

	file := args[0]
	lineRange, _ := cmd.Flags().GetString("lines")
	jsonOutput, _ := cmd.Flags().GetBool("json")
	statsOnly, _ := cmd.Flags().GetBool("stats")

	// Run git blame with porcelain output
	blameArgs := []string{"blame", "--porcelain"}
	if lineRange != "" {
		blameArgs = append(blameArgs, "-L", lineRange)
	}
	blameArgs = append(blameArgs, file)

	blameCmd := exec.Command("git", blameArgs...)
	blameOut, err := blameCmd.Output()
	if err != nil {
		return fmt.Errorf("git blame failed: %w", err)
	}

	// Parse porcelain blame output
	lines := parseBlame(string(blameOut))

	// Build a map of commit SHA → witness session
	sessionCache := make(map[string]*witnessInfo)

	for i := range lines {
		commit := lines[i].Commit
		if _, cached := sessionCache[commit]; cached {
			info := sessionCache[commit]
			if info != nil {
				lines[i].AuthorType = "agent"
				lines[i].Model = info.model
				lines[i].SessionID = info.sessionID
				lines[i].Author = fmt.Sprintf("agent/%s", info.model)
			} else {
				lines[i].AuthorType = "human"
				lines[i].Author = "human"
			}
			continue
		}

		// Check if this commit has a witness session
		info := findWitnessForCommit(gitDir, commit)
		sessionCache[commit] = info
		if info != nil {
			lines[i].AuthorType = "agent"
			lines[i].Model = info.model
			lines[i].SessionID = info.sessionID
			lines[i].Author = fmt.Sprintf("agent/%s", info.model)
		} else {
			lines[i].AuthorType = "human"
			lines[i].Author = "human"
		}
	}

	if statsOnly {
		printBlameStats(lines)
		return nil
	}

	if jsonOutput {
		data, _ := json.MarshalIndent(lines, "", "  ")
		fmt.Println(string(data))
		return nil
	}

	// Human-readable output
	for _, l := range lines {
		fmt.Printf("%4d │ %.7s │ %-22s │ %s\n", l.Line, l.Commit, l.Author, l.Content)
	}

	return nil
}

type witnessInfo struct {
	sessionID string
	model     string
	provider  string
}

func findWitnessForCommit(gitDir, commitSHA string) *witnessInfo {
	// Read commit message and look for Agent-Session trailer
	msg, err := getCommitMessage(commitSHA)
	if err != nil {
		return nil
	}

	sessionID := extractTrailer(msg, "Agent-Session")
	if sessionID == "" {
		return nil
	}

	// Try to read the manifest for richer info
	manifest, err := storage.ReadManifestFromRef(gitDir, sessionID)
	if err != nil {
		// Session exists but no sealed manifest — still count as agent
		// Try reading from active session
		session, err := protocol.ReadSession(gitDir, sessionID)
		if err != nil {
			return &witnessInfo{sessionID: sessionID, model: "unknown"}
		}
		return &witnessInfo{
			sessionID: sessionID,
			model:     session.Model,
			provider:  session.Provider,
		}
	}

	return &witnessInfo{
		sessionID: sessionID,
		model:     manifest.Session.Model,
		provider:  manifest.Session.Provider,
	}
}

func parseBlame(porcelain string) []blameLine {
	var lines []blameLine
	rawLines := strings.Split(porcelain, "\n")

	var currentCommit string
	lineNum := 0

	for _, raw := range rawLines {
		if len(raw) == 0 {
			continue
		}

		// Lines starting with a SHA are commit headers
		if len(raw) >= 40 && isHex(raw[:40]) {
			parts := strings.Fields(raw)
			currentCommit = parts[0][:7] // short SHA
			if len(parts) >= 3 {
				lineNum, _ = strconv.Atoi(parts[2])
			}
			continue
		}

		// Lines starting with tab are content lines
		if raw[0] == '\t' {
			lines = append(lines, blameLine{
				Line:    lineNum,
				Commit:  currentCommit,
				Content: raw[1:], // strip leading tab
			})
		}
	}

	return lines
}

func isHex(s string) bool {
	for _, c := range s {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}

func printBlameStats(lines []blameLine) {
	agentLines := 0
	humanLines := 0
	models := make(map[string]int)

	for _, l := range lines {
		if l.AuthorType == "agent" {
			agentLines++
			if l.Model != "" {
				models[l.Model]++
			}
		} else {
			humanLines++
		}
	}

	total := agentLines + humanLines
	if total == 0 {
		fmt.Println("No lines found.")
		return
	}

	agentPct := float64(agentLines) / float64(total) * 100
	humanPct := float64(humanLines) / float64(total) * 100

	fmt.Printf("Agent-authored:  %d lines (%.0f%%)\n", agentLines, agentPct)
	fmt.Printf("Human-authored:  %d lines (%.0f%%)\n", humanLines, humanPct)

	if len(models) > 0 {
		fmt.Println("\nBy model:")
		for model, count := range models {
			fmt.Printf("  %-30s %d lines\n", model, count)
		}
	}
}

// InferHunksFromDiff parses git diff output and creates hunk attributions.
// Used as fallback when agents don't emit hunk-level edit events.
func InferHunksFromDiff(diffOutput string) map[string][]events.Hunk {
	result := make(map[string][]events.Hunk)
	var currentFile string

	for _, line := range strings.Split(diffOutput, "\n") {
		if strings.HasPrefix(line, "+++ b/") {
			currentFile = strings.TrimPrefix(line, "+++ b/")
			continue
		}

		if strings.HasPrefix(line, "@@ ") && currentFile != "" {
			// Parse hunk header: @@ -old,count +new,count @@
			parts := strings.Split(line, " ")
			for _, p := range parts {
				if strings.HasPrefix(p, "+") && strings.Contains(p, ",") {
					nums := strings.TrimPrefix(p, "+")
					split := strings.Split(nums, ",")
					if len(split) == 2 {
						start, _ := strconv.Atoi(split[0])
						count, _ := strconv.Atoi(split[1])
						if start > 0 && count > 0 {
							result[currentFile] = append(result[currentFile], events.Hunk{
								Start:    start,
								Count:    count,
								HunkType: "add",
							})
						}
					}
				}
			}
		}
	}

	return result
}
