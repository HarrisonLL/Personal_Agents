# DevOps Agent storage design

[Architecture](../devops-agent.md) · One K3s cluster · One OCI Always Free MySQL HeatWave database

## Agreed access model

The agent and API server each connect directly to MySQL. They share Go code at
`src/shared/database` and run separate connection pools with separate credentials.
An API outage leaves the agent able to record incidents and publish hourly reports.

```mermaid
flowchart TB
    Worker[Go agent] --> Writer[Agent pool]
    Browser[Dashboard] --> API[Go API server]
    API --> Reader[API pool]
    Writer -->|Select, insert, update| DB[(Private MySQL endpoint)]
    Reader -->|Select only| DB
```

Use verified TLS inside the VCN. Limit each account to the three tables below.
Run migrations with a separate account. Neither runtime account needs DDL or
delete privileges. The API imports only the read operations. MySQL grants enforce
the boundary even if a caller bypasses the Go interface.

## Proposed schema

Use InnoDB, auto-increment BIGINT primary keys and UTC DATETIME(6) timestamps.
Expose IDs as decimal strings in JSON to preserve precision in the browser.
Keep filter and sort keys in columns. Reserve JSON for variable payloads.

```mermaid
erDiagram
    REPORTS }o..o{ INCIDENTS : references
    INCIDENTS ||--o{ INVESTIGATIONS : has
    REPORTS {
        bigint id PK
        datetime hour_start UK
        datetime generated_at
        string status
        json metrics
        json incident_ids
        text content
    }
    INCIDENTS {
        bigint id PK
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

One row covers the half-open interval from `hour_start` through just before the
next UTC hour. For example, the 17:00 run reports on 16:00–17:00 UTC. Upsert on
`hour_start` so retries preserve the report ID. Record missing coverage in metrics
and mark the report incomplete. A healthy report has an empty incident list.

Include every incident observed or active during that interval, even if it
recovered before the run. Store distinct incident IDs as a JSON array. This
relationship is logical only. MySQL cannot enforce a foreign key on each array
element. The writer must use committed IDs. Keep the Markdown summary accurate
as of generation even when linked incidents later resolve.

### Incidents

Define the fingerprint from the resource UID, stable rule ID and optional
container name using a canonical encoding. A replacement pod gets a new UID.
Exclude changing values such as timestamps and restart counts.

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
Keep model calls outside database transactions. A timeout leaves a factual report
available and allows a later attempt. Leave `analysis` NULL until the attempt succeeds.

Store the model's final report once in `analysis` as plain text with Markdown
formatting. The prompt asks for a summary of what happened, possible causes,
supporting evidence, recommended actions and steps to verify recovery. It asks
the model to distinguish observations from hypotheses and exclude credentials
and raw logs. These sections can change without a schema migration. The agent
only recommends actions.

## Queries and indexes

| Operation | Index or lookup |
| --- | --- |
| Latest report, date range or retry | Unique reports(hour_start) |
| Match an active incident | Unique incidents(open_fingerprint) |
| List incidents by status, newest first | incidents(status, last_seen, id) |
| Load a report's incidents | One batch lookup by incident primary key |
| Show attempts for an incident | investigations(incident_id, created_at, id) |

Start with a scan for hourly overlap using `first_seen < end` and
`(resolved_at IS NULL OR resolved_at > start)`. Measure before adding indexes.
Prometheus retains raw time series. Informer observations remain in memory.

## Review decisions and follow-up

- Start with Go's `database/sql` and parameterized queries. Keep SQL migrations
  versioned separately from the application.
- Retain all three tables initially. Review storage growth after 30 days.
  Any future purge must preserve references from retained reports.
- In the migration and repository PRs, test duplicate hourly writes, concurrent
  detections, recovery followed by recurrence, foreign key rejection, and denied
  writes using the API account.

MySQL references for the proposed deduplication constraint include
[generated columns](https://dev.mysql.com/doc/refman/8.4/en/create-table-generated-columns.html)
and [unique indexes](https://dev.mysql.com/doc/refman/8.4/en/create-index.html).
