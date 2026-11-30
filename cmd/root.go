// Package cmd defines the gh-review command tree.
package cmd

import (
	"errors"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/srnnkls/gh-review/internal/api"
	"github.com/srnnkls/gh-review/internal/output"
)

var (
	formatFlag string
	repoFlag   string
)

var rootCmd = &cobra.Command{
	Use:   "gh-review",
	Short: "Manage PR review comments",
	Long: `gh-review manages pull request review comments.

Start a review, add inline comments, edit or delete them, then submit
or discard the entire review.`,
}

// Execute runs the command named by the process arguments and exits 1 when it fails.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&formatFlag, "format", "f", "table", "Output format: table, plain, json")
	rootCmd.PersistentFlags().StringVarP(&repoFlag, "repo", "R", "", "Select repository using OWNER/REPO format")
}

// requireFlags marks the named flags of cmd required; naming a flag cmd lacks is a programming error.
func requireFlags(cmd *cobra.Command, names ...string) {
	for _, name := range names {
		if err := cmd.MarkFlagRequired(name); err != nil {
			panic(err)
		}
	}
}

// pendingReviewID returns explicit, or when it is empty the ID of the user's latest pending review on pr.
func pendingReviewID(client *api.Client, pr *api.PRRef, explicit string) (string, error) {
	if explicit != "" {
		return explicit, nil
	}
	review, err := client.LatestPendingReview(pr, api.PendingReviewsOptions{})
	if err != nil {
		return "", err
	}
	return review.ID, nil
}

func outputFormat() output.Format {
	switch formatFlag {
	case "plain":
		return output.FormatPlain
	case "json":
		return output.FormatJSON
	default:
		return output.FormatTable
	}
}

// resolvePR creates a PRRef from the PR argument and -R flag.
// Accepts: number, #number, or full GitHub URL.
func resolvePR(arg string) (*api.PRRef, error) {
	number, repoFromURL, err := api.ParsePRArg(arg)
	if err != nil {
		return nil, err
	}

	// URL-extracted repo takes precedence, then -R flag, then current repo
	repo := repoFromURL
	if repo == "" {
		repo = repoFlag
	}

	return api.NewPRRef(number, repo)
}

func resolveThreadID(client *api.Client, pr *api.PRRef, thread, comment string) (string, error) {
	thread = strings.TrimSpace(thread)
	comment = strings.TrimSpace(comment)

	if thread != "" {
		return thread, nil
	}
	if comment != "" {
		return client.ThreadIDByComment(pr, comment)
	}
	return "", errors.New("one of --thread or --comment is required")
}
