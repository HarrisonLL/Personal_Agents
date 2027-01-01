// Package prometheus reads alerts and metrics from the Prometheus HTTP API.
package prometheus

// Client provides queries for incident checks and hourly summaries.
// TODO: Support current alerts, 15 minutes of firing history and scrape
// coverage at a common evaluation time. Preserve source timestamps and
// surface partial responses so callers can detect incomplete monitoring.
type Client struct{}
