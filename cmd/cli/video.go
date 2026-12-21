package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"golang.org/x/term"

	"UlarCli/internal/jobs"
	"UlarCli/internal/video"

	"github.com/spf13/cobra"
)

var videoCmd = &cobra.Command{
	Use:   "video",
	Short: "Concatenate or convert videos",
	Args:  cobra.NoArgs,
	RunE:  func(cmd *cobra.Command, args []string) error { return cmd.Help() },
}

func init() {
	rootCmd.AddCommand(videoCmd)
}

func addOutputFlags(cmd *cobra.Command, description string) {
	cmd.Flags().Bool("allow-duration-mismatch", false, "Allow differences up to 120 seconds (above 5% still requires interactive approval)")
	cmd.Flags().String("output", "", description)
	cmd.Flags().Bool("overwrite", false, "Replace eligible existing movies and named lists, preserving inputs and metadata")
}

// A supplied empty filename must reach validation instead of selecting a default.
func filename(cmd *cobra.Command, name string) *string {
	flag := cmd.Flags().Lookup(name)
	if flag == nil || !flag.Changed {
		return nil
	}
	value := flag.Value.String()
	return &value
}

func process(cmd *cobra.Command, selection jobs.Selection) error {
	overwrite, err := cmd.Flags().GetBool("overwrite")
	if err != nil {
		return err
	}
	allowDuration, err := cmd.Flags().GetBool("allow-duration-mismatch")
	if err != nil {
		return err
	}
	requests, err := jobs.Discover(selection)
	if err != nil {
		return err
	}
	for i := range requests {
		j := &requests[i]
		j.Output = filename(cmd, "output")
		j.List = filename(cmd, "concatfile")
		j.Metadata = filename(cmd, "movieinfofile")
		j.Overwrite = overwrite
	}

	ctx := cmd.Context()
	tools, err := video.CheckTools(ctx)
	if err != nil {
		return err
	}
	cmd.PrintErrf("Inspecting %d job(s)...\n", len(requests))
	ins := jobs.Inspect(ctx, tools, requests)
	labels := make(map[string]string, len(requests))
	// Only the sequential worker emits job updates after the CLI starts its batch.
	var current string
	processing := true
	queue := jobs.NewQueue(tools, func(id string) {
		if id != "" && processing && id != current && labels[id] != "" && ctx.Err() == nil {
			current = id
			cmd.PrintErrf("Processing %s\n", labels[id])
		}
	})
	input, ok := cmd.InOrStdin().(*os.File)
	ids, err := queue.EnqueueBatch(ins, jobs.DurationPolicy{
		AllowMismatch:  allowDuration,
		NonInteractive: !ok || !term.IsTerminal(int(input.Fd())),
	})
	if err != nil {
		return err
	}
	for i, id := range ids {
		j := requests[i]
		labels[id] = j.Directory
		if j.Operation == jobs.Convert && len(j.Inputs) == 1 {
			labels[id] = j.Inputs[0]
		}
	}
	done, err := queue.Start(ctx)
	if err != nil {
		return err
	}
	summary := <-done
	processing = false
	if summary.Awaiting > 0 {
		resolveDurations(cmd, queue, summary, labels)
		summary = *queue.Snapshot().Last
	}
	for _, r := range summary.Results {
		label := labels[r.JobID]
		if r.Err != nil {
			cmd.PrintErrf("%s %s: %v\n", r.Status, label, r.Err)
		} else {
			fmt.Fprintf(cmd.OutOrStdout(), "%s %s -> %s\n", r.Status, label, r.MoviePath)
		}
		for _, warning := range r.Warnings {
			cmd.PrintErrf("warning %s: %s\n", label, warning)
		}
	}
	fmt.Fprintf(cmd.OutOrStdout(), "Completed %d, skipped %d, failed %d, cancelled %d\n",
		summary.Completed, summary.Skipped, summary.Failed, summary.Cancelled)
	if summary.Failed > 0 {
		return fmt.Errorf("%d video job(s) failed", summary.Failed)
	}
	return ctx.Err()
}

func resolveDurations(cmd *cobra.Command, q *jobs.Queue, summary jobs.Summary, labels map[string]string) {
	ctx := cmd.Context()
	interactive := true
	scanner := bufio.NewScanner(cmd.InOrStdin())
	for _, r := range summary.Results {
		if r.Status != jobs.Awaiting {
			continue
		}
		for {
			decision := "reject"
			if interactive && ctx.Err() == nil {
				cmd.PrintErrf("%s: %s Publish output? [y/N] ", labels[r.JobID], r.Approval)
				// An interrupt must also wake a prompt blocked on terminal input.
				answer := make(chan string, 1)
				go func() {
					if scanner.Scan() {
						answer <- strings.TrimSpace(scanner.Text())
					}
					close(answer)
				}()
				select {
				case line, ok := <-answer:
					if !ok {
						interactive = false
						if err := scanner.Err(); err != nil {
							cmd.PrintErrln(err)
						}
					}
					if strings.EqualFold(line, "yes") || strings.EqualFold(line, "y") {
						decision = "approve"
					}
				case <-ctx.Done():
				}
			}
			if ctx.Err() != nil {
				decision = "cancel"
			}
			if err := q.ResolveDuration(ctx, r.JobID, decision); err != nil {
				cmd.PrintErrln(err)
				if decision == "approve" {
					continue
				}
			}
			break
		}
	}
}
