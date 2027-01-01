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
// TODO: Keep factual results available if AI fails. Link investigations
// and make retries update the same hourly report.
func (g *Generator) Generate(ctx context.Context, hourUTC time.Time) error {
	return errors.ErrUnsupported
}
