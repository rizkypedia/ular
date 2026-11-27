package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var role string

var userCreateCmd = &cobra.Command{
	Use:   "create [NAME]",
	Short: "Erstellt einen neuen Benutzer",
	Args:  cobra.ExactArgs(1), // Erzwingt genau 1 Argument
	RunE: func(cmd *cobra.Command, args []string) error {
		username := args[0]
		fmt.Printf("Benutzer '%s' mit Rolle '%s' wurde erstellt.\n", username, role)
		return nil
	},
}

func init() {
	// Wichtig: An userCmd anhängen, nicht an rootCmd
	userCmd.AddCommand(userCreateCmd)

	userCreateCmd.Flags().StringVarP(&role, "role", "r", "member", "Rolle des Benutzers")
}
