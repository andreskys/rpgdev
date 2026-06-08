package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "rpgdev",
	Short: "rpgdev is an AI-assisted RPG dev helper",
	Long:  "rpgdev is a CLI tool that scans projects, runs LLM reviews, and automates fixes.",
	// 沒有 subcommand / args 時顯式顯示 help
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
