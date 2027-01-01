// Package incident coordinates health checks and tracks incident episodes.
package incident

import (
	"context"
	"errors"
)

// Manager coordinates one cluster's incident checks.
type Manager struct{}

// RunOnce checks current alerts, overlapping history and monitoring coverage.
// TODO: Reconcile actionable observations and queue newly opened episodes for
// investigation. Missing data cannot confirm recovery or cluster health.
func (m *Manager) RunOnce(ctx context.Context) error {
	return errors.ErrUnsupported
}
