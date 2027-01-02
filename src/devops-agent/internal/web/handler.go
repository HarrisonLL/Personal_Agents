// Package web serves the dashboard and its HTTP API.
package web

// Handler presents hourly reports and associated incident investigations.
//
// TODO:
//   - Read hourly reports, incident details and investigations with read-only credentials.
//   - Serve dashboard views and API responses with safe rendering of generated content.
//   - Keep email delivery disabled by default.
type Handler struct{}
