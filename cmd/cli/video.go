package main

import "github.com/spf13/cobra"

var videoCmd = &cobra.Command{
	Use:   "video",
	Short: "Concatenate and transform videos",
}

func init() {
	rootCmd.AddCommand(videoCmd)
}
