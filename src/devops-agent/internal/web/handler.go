// Package web serves the dashboard and its HTTP API.
package web

// Handler presents daily reports and associated incident investigations.
//
// TODO:
//   - Read saved reports, incident details and investigations with read-only credentials.
//   - Validate a protected POST for a completed UTC date, defaulting to yesterday.
//   - Call GetReport only for an explicit request. Keep GET requests read-only.
//   - Serve dashboard views and API responses with safe rendering of stored Markdown.
//   - Keep email delivery disabled by default.
type Handler struct{}
