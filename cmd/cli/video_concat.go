package main

import (
	"errors"

	"UlarCli/internal/jobs"

	"github.com/spf13/cobra"
)

func init() {
	var batch bool
	cmd := &cobra.Command{
		Use:     "concat DIR [DIR...]",
		Short:   "Join naturally ordered parts in each movie directory",
		Example: "  ular video concat ./Movie-A ./Movie-B\n  ular video concat ./Movies --batch",
		Args:    cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if batch && len(args) != 1 {
				return errors.New("--batch requires exactly one parent directory")
			}
			if (batch || len(args) > 1) && (cmd.Flags().Changed("output") || cmd.Flags().Changed("movieinfofile")) {
				return errors.New("--output and --movieinfofile require a single movie directory without --batch")
			}
			return process(cmd, jobs.Selection{Operation: jobs.Concatenate, Paths: args, Batch: batch})
		},
	}
	addOutputFlags(cmd, "Movie filename (default <directory>.mp4, single directory only)")
	cmd.Flags().BoolVar(&batch, "batch", false, "Process each immediate subdirectory of one parent")
	cmd.Flags().String("concatfile", "", "Keep a named parts list in each movie directory")
	cmd.Flags().String("movieinfofile", "", "Metadata filename (default <output-stem>_info.json, single directory only)")
	videoCmd.AddCommand(cmd)
}
