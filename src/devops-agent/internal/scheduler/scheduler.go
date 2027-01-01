// Package scheduler coordinates both periodic jobs in one agent process.
package scheduler

import (
	"context"
	"errors"
)

// Scheduler drives ten-minute checks and hourly reports.
type Scheduler struct{}

// Run coordinates jobs until cancellation.
// TODO: Prevent overlapping polls and finish the boundary poll before
// generating the previous UTC hour's report. Handle shutdown during a job.
func (s *Scheduler) Run(ctx context.Context) error {
	return errors.ErrUnsupported
}
