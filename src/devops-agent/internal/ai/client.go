// Package ai supplies text generation for investigations and reports.
package ai

// Client shares provider configuration across both workflows.
// TODO: Accept sanitized prompts, enforce timeouts and request limits,
// and return provider failures without logging credentials or prompts.
type Client struct{}
