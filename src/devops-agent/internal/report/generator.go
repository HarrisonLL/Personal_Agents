// Package report summarizes cluster health for each completed UTC hour.
package report

import (
	"context"
	"errors"
	"time"
)

// Generator combines hourly metrics, coverage and recorded incidents.
type Generator struct{}

// Generate produces Markdown for the hour starting at hourUTC.
//
// TODO:
//   - Fetch hourly metrics, monitoring coverage and incident records for the UTC window.
//   - Summarize verified numbers, highlight gaps and link available investigations.
//   - Request an educational AI summary and fall back to factual Markdown if unavailable.
//   - Upsert the report by UTC hour so retries cannot create duplicates.
func (g *Generator) Generate(ctx context.Context, hourUTC time.Time) error {
	return errors.ErrUnsupported
}
