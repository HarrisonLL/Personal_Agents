// Package prometheus reads alerts and metrics from the Prometheus HTTP API.
package prometheus

// Client provides queries for incident checks and daily summaries.
//
// TODO:
//   - Query current alerts and 15 minutes of firing history at the same evaluation time.
//   - Check scrape coverage against expected targets.
//   - Read historical Pod readiness, restarts and resource usage for a selected UTC day.
//   - Decode labels, values and source timestamps for alerts and metric queries.
//   - Surface warnings and incomplete responses to callers.
type Client struct{}
