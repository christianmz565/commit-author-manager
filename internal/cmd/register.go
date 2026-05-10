package cmd

import (
	"fmt"
	"os"

	"github.com/christianmz565/commit-author-manager/internal/config"
	"github.com/christianmz565/commit-author-manager/internal/git"
	"github.com/spf13/cobra"
)

var registerCmd = &cobra.Command{
	Use:   "register <code>",
	Short: "Register the current Git user under the given code",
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
			fmt.Fprintf(os.Stderr, "Error loading config. Please run 'cam init' first. Details: %v\n", err)
			os.Exit(1)
		}

		name, err := git.GetConfigValue("user.name")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error getting user.name: %v\n", err)
			os.Exit(1)
		}
		if name == "" {
			fmt.Fprintln(os.Stderr, "Error: git user.name is not set locally or globally.")
			os.Exit(1)
		}

		email, err := git.GetConfigValue("user.email")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error getting user.email: %v\n", err)
			os.Exit(1)
		}
		if email == "" {
			fmt.Fprintln(os.Stderr, "Error: git user.email is not set locally or globally.")
			os.Exit(1)
		}

		cfg.AddAuthor(config.Author{
			Code:     code,
			Username: name,
			Email:    email,
		})

		if err := config.Save(gitRoot, cfg); err != nil {
			fmt.Fprintf(os.Stderr, "Error saving config: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Registered author '%s' (%s <%s>)\n", code, name, email)
	},
}

func init() {
	rootCmd.AddCommand(registerCmd)
}
