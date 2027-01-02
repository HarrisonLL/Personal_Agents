// Package ai supplies text generation only for incident investigations.
package ai

// Client sends incident evidence to the configured provider.
//
// TODO:
//   - Send a sanitized prompt to the configured provider.
//   - Enforce request limits and honor cancellation and deadlines.
//   - Return generated text or a provider error without logging prompts or credentials.
type Client struct{}
