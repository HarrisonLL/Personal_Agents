// Package diagnosis gathers read-only Kubernetes diagnostics.
package diagnosis

// K8sGPT runs targeted CLI checks for an affected resource.
// TODO: Limit execution time, request JSON without AI explanation and
// match findings to the resource. A transient issue may already be gone.
type K8sGPT struct{}
