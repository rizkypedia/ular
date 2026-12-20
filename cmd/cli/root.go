package main

import "github.com/spf13/cobra"

var rootCmd = &cobra.Command{
	Use:           "ular",
	Short:         "Join or convert local videos to H.264 MP4",
	SilenceUsage:  true,
	SilenceErrors: true,
}
