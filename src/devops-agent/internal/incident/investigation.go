package incident

// Investigator explains newly opened episodes using collected evidence.
// TODO: Bound and redact inputs, save one successful analysis per episode,
// and keep observed facts separate from hypotheses. Never apply fixes.
type Investigator struct{}
