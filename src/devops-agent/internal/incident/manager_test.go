package incident

import (
	"slices"
	"testing"
	"time"
)

var rules = []string{"KubePodCrashLooping"}

func sample(minute int, state State) Observation {
	return Observation{
		Key:   Key{Rule: rules[0], Kind: "Pod", Namespace: "apps", Resource: "worker", Container: "crawler"},
		At:    time.Date(2026, 1, 1, 0, minute, 0, 0, time.UTC),
		State: state, Severity: "warning", UID: "pod-a",
	}
}

func check(t *testing.T, changes []Change, want ...Action) {
	t.Helper()
	var got []Action
	for _, c := range changes {
		got = append(got, c.Action)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("actions %v, want %v", got, want)
	}
}

func TestOverlappingPolls(t *testing.T) {
	first, again := sample(6, Firing), sample(12, Firing)
	again.Severity = "critical"
	again.UID = ""
	changes := Reconcile(rules, nil, []Observation{first, first})
	check(t, changes, Opened)
	changes = Reconcile(rules, []Episode{changes[0].Episode}, []Observation{first, again})
	check(t, changes, Updated)
	e := changes[0].Episode
	if e.FirstSeen != first.At || e.LastSeen != again.At || e.Severity != "critical" || e.UID != first.UID {
		t.Fatalf("unexpected episode %+v", e)
	}
}

func TestRecoveryAndRecurrence(t *testing.T) {
	first, end, next := sample(1, Firing), sample(4, Recovered), sample(7, Firing)
	batch := []Observation{next, end, first}
	changes := Reconcile(rules, nil, batch)
	check(t, changes, Opened, Resolved, Opened)
	closed := changes[1].Episode
	if closed.LastSeen != first.At || closed.ResolvedAt != end.At || changes[2].Episode.FirstSeen != next.At || batch[0] != next {
		t.Fatalf("unexpected timeline %+v", changes)
	}
	check(t, Reconcile(rules, []Episode{closed}, []Observation{first, end}))
}

func TestOnlyExplicitRecovery(t *testing.T) {
	open := Reconcile(rules, nil, []Observation{sample(1, Firing)})
	check(t, open, Opened)
	latest := []Episode{open[0].Episode}
	check(t, Reconcile(rules, latest, nil))
	check(t, Reconcile(rules, latest, []Observation{sample(2, Unknown)}))
	other := sample(3, Recovered)
	other.UID = "pod-b"
	check(t, Reconcile(rules, latest, []Observation{other}))
	other.State = Firing
	changes := Reconcile(rules, latest, []Observation{other})
	check(t, changes, Resolved, Opened)
	if changes[1].Episode.UID != "pod-b" {
		t.Fatal("replacement inherited the old UID")
	}
}

func TestOnlyAllowedRulesAndDistinctResources(t *testing.T) {
	a := sample(1, Firing)
	check(t, Reconcile(nil, nil, []Observation{a}))
	info := a
	info.Rule = "Watchdog"
	b := a
	b.Namespace = "other"
	if a.Fingerprint() == b.Fingerprint() {
		t.Fatal("namespace collision")
	}
	check(t, Reconcile(rules, nil, []Observation{info, a, b}), Opened, Opened)
}

func TestReplayWithLateUID(t *testing.T) {
	first, second, end := sample(1, Firing), sample(2, Firing), sample(3, Recovered)
	first.UID = ""
	batch := []Observation{first, second, end}
	changes := Reconcile(rules, nil, batch)
	check(t, changes, Opened, Updated, Resolved)
	closed := changes[2].Episode
	if closed.UID != second.UID {
		t.Fatal("missing UID after update")
	}
	check(t, Reconcile(rules, []Episode{closed}, batch))
}
