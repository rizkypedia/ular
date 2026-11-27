package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var port int
var verbose bool

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Startet den Server",
	RunE: func(cmd *cobra.Command, args []string) error {
		if verbose {
			fmt.Println("[DEBUG] Verbose-Modus ist aktiv")
		}
		fmt.Printf("Server läuft auf Port %d...\n", port)
		return nil
	},
}

func init() {
	// Beim Root-Command registrieren
	rootCmd.AddCommand(serveCmd)

	// Lokales Flag, gilt nur für 'serve'
	serveCmd.Flags().IntVarP(&port, "port", "p", 8080, "Port für den Server")

	serveCmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "Aktiviert detaillierte Ausgabe")
}
