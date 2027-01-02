package incident

// Investigator explains newly opened episodes using collected evidence.
//
// TODO:
//   - Collect evidence for newly opened episodes that lack a successful investigation.
//   - Redact sensitive fields and limit the amount of evidence sent to AI.
//   - Send the evidence to the AI client with a prompt asking for facts, hypotheses and suggested checks.
//   - Bound retries on transient failures and honor cancellation.
//   - Save the AI response as plain text in MySQL investigations.analysis once per episode.
//   - Keep recommendations read-only. Never execute suggested fixes.
type Investigator struct{}
