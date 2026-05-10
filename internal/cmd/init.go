package cmd

import (
	"fmt"
	"os"

	"github.com/christianmz565/commit-author-manager/internal/config"
	"github.com/christianmz565/commit-author-manager/internal/git"
	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize the cam configuration in the current Git repository",
	Run: func(cmd *cobra.Command, args []string) {
		gitRoot, err := git.FindGitRoot()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		configPath := gitRoot + "/" + config.ConfigFileName
		if _, err := os.Stat(configPath); err == nil {
			fmt.Println("Configuration already initialized at", configPath)
			return
		}

		cfg := &config.Config{Authors: []config.Author{}}
		if err := config.Save(gitRoot, cfg); err != nil {
			fmt.Fprintf(os.Stderr, "Error creating config file: %v\n", err)
			os.Exit(1)
		}

		fmt.Println("Initialized empty cam configuration at", configPath)
	},
}

func init() {
	rootCmd.AddCommand(initCmd)
}
