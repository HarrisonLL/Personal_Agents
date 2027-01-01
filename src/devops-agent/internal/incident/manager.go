// Package incident reconciles normalized Prometheus observations for one cluster.
package incident

import (
	"slices"
	"strings"
	"time"
)

// Key identifies a condition across polls. Severity and UID can change or be absent.
type Key struct {
	Rule, Kind, Namespace, Resource, Container string
}

// Fingerprint uses a separator outside Kubernetes names and Prometheus rule names.
func (k Key) Fingerprint() string {
	return strings.Join([]string{k.Rule, k.Kind, k.Namespace, k.Resource, k.Container}, "/")
}

type State uint8

const (
	Unknown State = iota
	Firing
	Recovered // Explicit confirmation, never inferred from a missing sample.
)

type Observation struct {
	Key
	At            time.Time // Source timestamp, not the time the poll ran.
	State         State
	Severity, UID string
}

type Episode struct {
	Key
	FirstSeen, LastSeen, ResolvedAt time.Time
	Severity, UID                   string
}

type Action string

const (
	Opened   Action = "opened"
	Updated  Action = "updated"
	Resolved Action = "resolved"
)

type Change struct {
	Action  Action
	Episode Episode
}

// Reconcile returns ordered changes for one poll. Supply the latest episode
// per key, including resolved episodes, to deduplicate overlapping history.
// Apply changes in order and persist them before investigating Opened episodes.
// Inputs are unchanged so a failed write can be retried from the same snapshot.
func Reconcile(allowedRules []string, latest []Episode, batch []Observation) []Change {
	current := make(map[Key]Episode, len(latest))
	for _, e := range latest {
		current[e.Key] = e
	}
	ordered := slices.Clone(batch)
	slices.SortStableFunc(ordered, func(a, b Observation) int { return a.At.Compare(b.At) })
	var changes []Change
	for _, o := range ordered {
		if !slices.Contains(allowedRules, o.Rule) || o.Rule == "" || o.Kind == "" || o.Resource == "" || o.At.IsZero() {
			continue
		}
		e, found := current[o.Key]
		if found && (!o.At.After(e.LastSeen) || !o.At.After(e.ResolvedAt)) {
			continue
		}
		open := found && e.ResolvedAt.IsZero()
		replaced := open && o.UID != "" && e.UID != "" && o.UID != e.UID
		switch o.State {
		case Recovered:
			if !open || replaced {
				continue
			}
			e.ResolvedAt = o.At
			changes = append(changes, Change{Resolved, e})
		case Firing:
			if replaced {
				e.ResolvedAt = o.At
				changes = append(changes, Change{Resolved, e})
			}
			if !open || replaced {
				e = Episode{Key: o.Key, FirstSeen: o.At, LastSeen: o.At, UID: o.UID, Severity: o.Severity}
				changes = append(changes, Change{Opened, e})
			} else {
				e.LastSeen = o.At
				e.Severity = o.Severity
				if o.UID != "" {
					e.UID = o.UID
				}
				changes = append(changes, Change{Updated, e})
			}
		default:
			continue
		}
		current[o.Key] = e
	}
	return changes
}
