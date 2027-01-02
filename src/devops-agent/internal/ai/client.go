// Package ai supplies text generation for investigations and reports.
package ai

// Client shares provider configuration across both workflows.
//
// TODO:
//   - Send a sanitized prompt to the configured provider.
//   - Enforce request limits and honor cancellation and deadlines.
//   - Return generated text or a provider error without logging prompts or credentials.
type Client struct{}
