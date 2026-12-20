package main

import (
	"errors"
	"os"

	"UlarCli/internal/jobs"

	"github.com/spf13/cobra"
)

func init() {
	cmd := &cobra.Command{
		Use:   "convert FILE|DIR",
		Short: "Convert one video or each video directly inside a directory",
		Long:  "Convert independent videos to H.264 MP4. Skip compatible MP4s and create missing metadata. Incompatible MP4s use a -converted suffix by default.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			info, err := os.Stat(args[0])
			if err != nil {
				return err
			}
			if info.IsDir() && cmd.Flags().Changed("output") {
				return errors.New("--output requires a single video file")
			}
			return process(cmd, jobs.Selection{Operation: jobs.Convert, Paths: args, Files: !info.IsDir()})
		},
	}
	addOutputFlags(cmd, "Movie filename for a single video (default <input-stem>.mp4)")
	videoCmd.AddCommand(cmd)
}
