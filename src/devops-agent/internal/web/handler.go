// Package web serves the dashboard and its HTTP API.
package web

// Handler presents daily reports and associated incident investigations.
//
// TODO:
//   - Read saved reports, incident details and investigations with read-only credentials.
//   - Validate a protected POST for a completed UTC date, defaulting to yesterday.
//   - Call the daily generator only on explicit request. Keep GET requests read-only.
//   - Serve dashboard views and API responses with safe rendering of generated content.
//   - Keep email delivery disabled by default.
type Handler struct{}
