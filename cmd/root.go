package cmd

import (
	"fmt"
	"os"

	"example.com/gh-activity/activity"
	"github.com/spf13/cobra"
)

var rootCommand = &cobra.Command{
	Use: "gh-activity",
	Short: "GitHub User Activity CLI",
	RunE: RunGitHubActivity,
}

var limit int

func init() {
	rootCommand.Flags().IntVarP(&limit, "limit", "l", 15, "limit number of events")
}

func RunGitHubActivity (cmd *cobra.Command, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("please provide a GitHub username")
	}

	username := args[0]

	events, err := activity.FetchUserActivity(username, limit)
	if err != nil {
		return err
	}

	err = activity.ShowUserActivity(events)
	return err
}

func Execute() {
	err := rootCommand.Execute()
	if err != nil {
		os.Exit(1)
	}
}