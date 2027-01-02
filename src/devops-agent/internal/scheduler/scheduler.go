// Package scheduler coordinates a single Kubernetes CronJob invocation.
package scheduler

import (
	"context"
	"errors"
)

// Scheduler orders incident collection and hourly reporting.
type Scheduler struct{}

// RunOnce executes one cycle and returns without waiting for the next tick.
//
// TODO:
//   - Run one incident check for this ten-minute Kubernetes CronJob invocation.
//   - After collection, check MySQL for the latest completed UTC hour, even on delayed starts.
//   - Generate a missing report and flag incomplete coverage if collection failed.
//   - Propagate cancellation and return after this cycle. Kubernetes schedules the next run.
func (s *Scheduler) RunOnce(ctx context.Context) error {
	return errors.ErrUnsupported
}
