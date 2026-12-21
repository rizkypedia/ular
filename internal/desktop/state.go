package desktop

import "UlarCli/internal/jobs"

type State struct {
	StartupError                     string
	Active, Cancelling, ConfirmClose bool
	Pending, History                 []Item
	Current                          *Item
	Last                             *Counts
}

type Counts struct {
	Completed, Skipped, Failed, Cancelled, Awaiting int
}

type Item struct {
	ID, RetryOf, Status, Directory, MoviePath, MetadataPath, Error, Approval string
	Inputs, Warnings                                                         []string
	Filename                                                                 string
	ElapsedSeconds, MediaSeconds                                             float64
	Percent, Speed, ETASeconds                                               *float64
}

func message(err error) string {
	if err != nil {
		return err.Error()
	}
	return ""
}

func item(j jobs.JobState) Item {
	p := j.Progress
	v := Item{
		ID: j.JobID, RetryOf: j.RetryOf, Status: string(j.Status), Directory: j.Request.Directory,
		Inputs: j.Request.Inputs, MoviePath: j.MoviePath, MetadataPath: j.Result.MetadataPath,
		Approval: j.Result.Approval, Error: message(j.Result.Err), Warnings: j.Result.Warnings, Filename: p.Filename,
		ElapsedSeconds: p.Elapsed.Seconds(), MediaSeconds: p.MediaTime.Seconds(),
		Percent: p.Percent, Speed: p.Speed,
	}
	if p.ETA != nil {
		seconds := p.ETA.Seconds()
		v.ETASeconds = &seconds
	}
	return v
}

func (s *Service) Snapshot() State {
	s.mu.Lock()
	defer s.mu.Unlock()
	q := s.queue.Snapshot()
	state := State{StartupError: message(s.startup), Active: q.Active, Cancelling: q.Cancelling, ConfirmClose: s.confirming}
	for _, j := range q.Pending {
		state.Pending = append(state.Pending, item(j))
	}
	for _, j := range q.History {
		state.History = append(state.History, item(j))
	}
	if q.Current != nil {
		current := item(*q.Current)
		state.Current = &current
	}
	if last := q.Last; last != nil {
		state.Last = &Counts{last.Completed, last.Skipped, last.Failed, last.Cancelled, last.Awaiting}
	}
	return state
}
