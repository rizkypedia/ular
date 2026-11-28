package cmd

import (
	"UlarCli/internal"
	"fmt"

	"github.com/spf13/cobra"
)

var concatFileName string

var videoConcatCmd = &cobra.Command{
	Use:   "concat [DIR]",
	Short: "Reads a direcory of splitted video files and concatenate them in a file",
	Args:  cobra.ExactArgs(1), // Erzwingt genau 1 Argument
	RunE: func(cmd *cobra.Command, args []string) error {
		directory := args[0]
		fmt.Printf("Reading directory '%s'\n", directory)
		internal.CreateConcatFileFromDir(directory, concatFileName)
		return nil
	},
}

func init() {
	// Wichtig: An videoConcatCmd anhängen, nicht an rootCmd
	videoCmd.AddCommand(videoConcatCmd)

	videoConcatCmd.Flags().StringVar(&concatFileName, "concatfile", "concat.txt", "Name of the concat file")
}
