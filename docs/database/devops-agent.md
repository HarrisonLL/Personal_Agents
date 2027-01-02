# DevOps Agent storage design

[Architecture](../devops-agent.md) · One K3s cluster · One OCI Always Free MySQL HeatWave database

## Agreed access model

The agent and the server-rendered Go dashboard share `src/devops-agent/internal/storage`.
Each process owns its connection pool and credentials. Monitoring continues
when the dashboard is offline. Grafana reads metrics from Prometheus only.

Blue identifies our code, green identifies third-party software and amber
identifies managed services.

```mermaid
flowchart TB
    subgraph Apps["Our Go applications"]
        Agent[DevOps agent]
        Web[Report dashboard]
        R[Daily report service]
    end
    Agent -->|SELECT, INSERT, UPDATE| DB[(OCI MySQL HeatWave)]
    Web -->|SELECT only| DB
    Web -->|On demand| R
    R -->|SELECT and report INSERT| DB
    R -->|Daily metrics| Prom
    Web -->|Embed metrics| Grafana[Grafana OSS]
    Grafana -->|Query| Prom[Prometheus]
    classDef ours fill:#dbeafe,stroke:#2563eb,color:#172554,stroke-width:2px
    classDef reuse fill:#dcfce7,stroke:#15803d,color:#14532d
    classDef managed fill:#fef3c7,stroke:#b45309,color:#78350f
    class Agent,Web,R ours
    class Grafana,Prom reuse
    class DB managed
```

Use the private endpoint with verified TLS inside the VCN. Use separate credentials.
The worker reads and writes incidents and investigations. Dashboard browsing
has SELECT only. The report service reads all three tables and can INSERT only into
reports. Run migrations separately. No runtime account needs DDL or DELETE.

## Proposed schema

Use InnoDB, auto-increment BIGINT primary keys and UTC DATETIME(6) timestamps.
Store IDs in JSON as decimal strings to preserve precision.
Keep filter and sort keys in columns. Reserve JSON for variable payloads.

```mermaid
erDiagram
    REPORTS }o..o{ INCIDENTS : references
    INCIDENTS ||--o{ INVESTIGATIONS : has
    REPORTS {
        bigint id PK
        date report_date UK
        datetime generated_at
        string status
        json metrics
        json incident_ids
        text content
    }
    INCIDENTS {
        bigint id PK
        string incident_type
        string fingerprint
        string open_fingerprint UK
        string status
        string severity
        datetime first_seen
        datetime last_seen
        datetime resolved_at
        json resource
        json evidence
    }
    INVESTIGATIONS {
        bigint id PK
        bigint incident_id FK
        datetime created_at
        string status
        string model
        text analysis
    }
```

### Reports

One requested UTC day maps to one unique DATE key, `report_date`. Include
midnight at the start and exclude midnight of the next day. Return a saved
snapshot before querying Prometheus. Reports never call AI. If concurrent inserts conflict,
read the existing row. Record gaps in metrics and mark coverage incomplete.

Include every incident observed or active during that interval, even if it
recovered before the run. Store distinct incident IDs as a JSON array. This
relationship is logical only. MySQL cannot enforce a foreign key on each array
element. The writer must use committed IDs. Keep the Markdown summary accurate
as of generation even when linked incidents later resolve.

### Incidents

Map Prometheus alert names to a stable `incident_type`. For example,
a Prometheus KubePodCrashLooping alert and a K8sGPT CrashLoopBackOff finding
for the same container contribute evidence to one incident.

Build a canonical fingerprint from type, kind, namespace, resource name and
container when relevant. Attach matching diagnostics as evidence only. Store
UIDs as evidence since some alerts omit them. A confirmed replacement UID starts
a separate episode. Without a UID, a rapid same-name replacement may be missed.
Keep ambiguous matches separate. Exclude timestamps, severity and restart counts.

- First detection opens a row. Repeat detections advance `last_seen` and update
  severity and sanitized evidence while preserving `first_seen`.
- Generate `open_fingerprint` as `CASE WHEN status = 'OPEN' THEN fingerprint ELSE NULL END`.
  Require a non-null fingerprint and a unique index on the generated column.
  Concurrent detections converge on one open row. Resolved rows may share NULL.
- Resolve only on confirmed recovery. Set `resolved_at` and change status in
  the same update. Missing observations leave the incident open. A recurrence
  after recovery creates a new row with the same fingerprint.

### Investigations

Store each attempt against an existing incident with a restrictive foreign key.
Write a pending attempt before calling the model, then record success or failure.
Keep model calls outside database transactions. An investigation timeout allows a later attempt
and does not block report retrieval. Leave `analysis` NULL until the attempt succeeds.

Store the model's investigation analysis once in `analysis` as plain text with Markdown
formatting. The prompt asks for a summary of what happened, possible causes,
supporting evidence, recommended actions and steps to verify recovery. It asks
the model to distinguish observations from hypotheses and exclude credentials
and raw logs. These sections can change without a schema migration. The agent
only recommends actions.

## Queries and indexes

| Operation | Index or lookup |
| --- | --- |
| Latest report, date range or retry | Unique reports(report_date) |
| Match an active incident | Unique incidents(open_fingerprint) |
| List incidents by status, newest first | incidents(status, last_seen, id) |
| Load a report's incidents | One batch lookup by incident primary key |
| Show attempts for an incident | investigations(incident_id, created_at, id) |

Start with a scan for daily overlap using `first_seen < end` and
`(resolved_at IS NULL OR resolved_at > start)`. Measure before adding indexes.
Prometheus retains raw time series. Store only report summaries and sanitized evidence.
Use observation times from the reporting window for historical alerts. Replaying
a past alert must not reopen a resolved episode or advance last_seen to the scan time.

## Review decisions and follow-up

- Start with Go's `database/sql` and parameterized queries. Keep SQL migrations
  versioned separately from the application.
- Retain all three tables initially. Review storage growth after 30 days.
  Any future purge must preserve references from retained reports.
- In the migration and repository PRs, test duplicate daily inserts, concurrent
  detections, recovery followed by recurrence, foreign key rejection, and denied
  writes using the dashboard account. Test that matching sources produce one
  incident and that replaying a completed day preserves its incident IDs.

MySQL references for the proposed deduplication constraint include
[generated columns](https://dev.mysql.com/doc/refman/8.4/en/create-table-generated-columns.html)
and [unique indexes](https://dev.mysql.com/doc/refman/8.4/en/create-index.html).
