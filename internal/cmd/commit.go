package cmd

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/christianmz565/commit-author-manager/internal/config"
	"github.com/christianmz565/commit-author-manager/internal/git"
	"github.com/spf13/cobra"
)

var commitCmd = &cobra.Command{
	Use:   "commit <code> [args...]",
	Short: "Commit as a registered author",
	Args:  cobra.MinimumNArgs(1),
	DisableFlagParsing: true,
	Run: func(cmd *cobra.Command, args []string) {
		code := args[0]
		commitArgs := args[1:]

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

		author, found := cfg.GetAuthor(code)
		if !found {
			fmt.Fprintf(os.Stderr, "Error: Author code '%s' not found in configuration.\n", code)
			os.Exit(1)
		}

		backupName, err := getExactLocalConfig("user.name")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to read local git config: %v\n", err)
			os.Exit(1)
		}
		backupEmail, err := getExactLocalConfig("user.email")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to read local git config: %v\n", err)
			os.Exit(1)
		}

		defer func() {
			restoreConfig("user.name", backupName)
			restoreConfig("user.email", backupEmail)
		}()

		if err := git.SetLocalConfigValue("user.name", author.Username); err != nil {
			fmt.Fprintf(os.Stderr, "Error setting temporary user.name: %v\n", err)
			return
		}
		if err := git.SetLocalConfigValue("user.email", author.Email); err != nil {
			fmt.Fprintf(os.Stderr, "Error setting temporary user.email: %v\n", err)
			return
		}

		if err := git.Commit(commitArgs); err != nil {
			os.Exit(1)
		}
	},
}

func getExactLocalConfig(key string) (string, error) {
	gitPath, err := git.FindGitRoot()
	if err != nil {
		return "", err
	}
	_ = gitPath

	cmdLocal := exec.Command("git", "config", "--local", "--get", key)
	out, err := cmdLocal.Output()
	if err != nil {
		if exitError, ok := err.(*exec.ExitError); ok && exitError.ExitCode() == 1 {
			return "", nil
		}
		return "", err
	}
	return string(out), nil
}

func restoreConfig(key, backupValue string) {
	if backupValue == "" {
		_ = git.UnsetLocalConfigValue(key)
	} else {
		_ = git.SetLocalConfigValue(key, string(backupValue))
	}
}

func init() {
	rootCmd.AddCommand(commitCmd)
}
