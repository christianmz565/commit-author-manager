package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:     "cam",
	Short:   "Commit Author Manager",
	Long:    `A CLI tool to manage Git authors and seamlessly commit as different users by temporarily swapping local git configurations.`,
	Version: "1.0.0",
}

func Execute() error {
	return rootCmd.Execute()
}
