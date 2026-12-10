package cmd

import (
	"UlarCli/internal"
	"fmt"

	"github.com/spf13/cobra"
)

var concatFileName string
var output string
var movieInfoFile string
var videoConcatCmd = &cobra.Command{
	Use:   "concat [DIR]",
	Short: "Reads a direcory of splitted video files and concatenate them in a file",
	Args:  cobra.ExactArgs(1), // Erzwingt genau 1 Argument
	RunE: func(cmd *cobra.Command, args []string) error {
		directory := args[0]
		fmt.Printf("Reading directory '%s'\n", directory)
		result := internal.CreateConcatFileFromDir(directory, concatFileName)
		fmt.Printf("Concatenating files containing in %s", result)
		internal.TransformVideoFromFile(result, directory+"/"+output)
		fmt.Println("Creating Movie Info file")
		internal.CreateMovieInfo(directory + "/" + movieInfoFile)
		fmt.Println("Finish")
		return nil
	},
}

func init() {
	// Wichtig: An videoConcatCmd anhängen, nicht an rootCmd
	videoCmd.AddCommand(videoConcatCmd)
	videoConcatCmd.Flags().StringVar(&output, "output", "output.mp4", "Name of the outpit video file")
	videoConcatCmd.Flags().StringVar(&concatFileName, "concatfile", "concat.txt", "Name of the concat file")
	videoConcatCmd.Flags().StringVar(&movieInfoFile, "movieinfofile", "empty-movie_info.json", "Name of the Movie Info File")
}
