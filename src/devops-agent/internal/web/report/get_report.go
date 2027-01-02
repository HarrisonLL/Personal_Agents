// Package report summarizes cluster health for a requested UTC day.
package report

import (
	"context"
	"errors"
	"time"
)

// Service combines daily metrics, coverage and recorded incidents.
type Service struct{}

// GetReport returns saved or newly assembled Markdown for the completed day starting at dayUTC.
//
// TODO:
//   - Reuse saved reports and coalesce concurrent requests for the same date.
//   - Fetch daily metrics, monitoring coverage and incident records for the UTC window.
//   - Summarize verified numbers, highlight gaps and link available investigations.
//   - Render Pod readiness, restarts, CPU, memory and incident status with a Go template.
//   - Insert once per UTC date and return the saved report on conflict.
func (s *Service) GetReport(ctx context.Context, dayUTC time.Time) (markdown string, err error) {
	return "", errors.ErrUnsupported
}
