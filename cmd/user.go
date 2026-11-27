package cmd

import "github.com/spf13/cobra"

var userCmd = &cobra.Command{
	Use:   "user",
	Short: "Verwaltet Benutzer",
}

func init() {
	rootCmd.AddCommand(userCmd)
}
