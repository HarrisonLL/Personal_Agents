package incident

// Evidence groups the inputs for one investigation.
//
// TODO:
//   - Fetch metrics around the alert timestamp, including resource usage and restarts.
//   - Collect matching K8sGPT findings and similar incidents from MySQL in parallel with metrics.
//   - Combine results by resource and time, marking unavailable sources explicitly.
type Evidence struct{}
