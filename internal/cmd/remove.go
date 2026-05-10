package cmd

import (
	"fmt"
	"os"

	"github.com/christianmz565/commit-author-manager/internal/config"
	"github.com/christianmz565/commit-author-manager/internal/git"
	"github.com/spf13/cobra"
)

var removeCmd = &cobra.Command{
	Use:   "remove <code>",
	Short: "Remove an author from the configuration",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		code := args[0]

		gitRoot, err := git.FindGitRoot()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		cfg, err := config.Load(gitRoot)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
			os.Exit(1)
		}

		if cfg.RemoveAuthor(code) {
			if err := config.Save(gitRoot, cfg); err != nil {
				fmt.Fprintf(os.Stderr, "Error saving config: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("Removed author '%s'\n", code)
		} else {
			fmt.Printf("Author '%s' not found.\n", code)
		}
	},
}

func init() {
	rootCmd.AddCommand(removeCmd)
}
