// Package report summarizes cluster health for a requested UTC day.
package report

import (
	"context"
	"errors"
	"time"
)

// Generator combines daily metrics, coverage and recorded incidents.
type Generator struct{}

// Generate produces Markdown for the completed day starting at dayUTC.
//
// TODO:
//   - Reuse saved reports and coalesce concurrent requests for the same date.
//   - Fetch daily metrics, monitoring coverage and incident records for the UTC window.
//   - Summarize verified numbers, highlight gaps and link available investigations.
//   - Request an educational AI summary and fall back to factual Markdown if unavailable.
//   - Insert once per UTC date and return the saved report on conflict.
func (g *Generator) Generate(ctx context.Context, dayUTC time.Time) (markdown string, err error) {
	return "", errors.ErrUnsupported
}
