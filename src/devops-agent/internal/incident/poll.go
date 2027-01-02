// Package incident coordinates health checks and tracks incident episodes.
package incident

import (
	"context"
	"errors"
)

// Manager coordinates one cluster's incident checks.
type Manager struct{}

// RunOnce checks current alerts, overlapping history and monitoring coverage.
//
// TODO:
//   - Query current alerts, recent firing history and monitoring coverage concurrently.
//   - Normalize actionable alerts and reconcile them with the latest stored episodes.
//   - Treat gaps as unknown. Require explicit evidence of recovery.
//   - Persist episode changes and start investigations for newly opened incidents.
func (m *Manager) RunOnce(ctx context.Context) error {
	return errors.ErrUnsupported
}
