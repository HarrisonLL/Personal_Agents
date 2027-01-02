// Package diagnosis gathers read-only Kubernetes diagnostics.
package diagnosis

// K8sGPT runs targeted CLI checks for an affected resource.
//
// TODO:
//   - Run a time-limited K8sGPT scan for the relevant namespace and resource kind.
//   - Request JSON with AI explanation disabled.
//   - Match findings to the affected resource and distinguish an empty result from a failed scan.
type K8sGPT struct{}
