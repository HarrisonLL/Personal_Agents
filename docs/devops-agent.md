# DevOps Agent architecture

## Purpose

- **Find incidents.** Detect failures, preserve evidence before it disappears,
  and track each episode through confirmed recovery.
- **Teach Kubernetes and distributed systems.** Use observed behavior to explain
  a mechanism, show the evidence behind the explanation and suggest a read-only
  check the reader can repeat.

A Kubernetes CronJob runs one incident check every ten minutes and exits.
The Go dashboard retrieves a daily report only when requested. No reports
are scheduled or backfilled automatically.
The agent can recommend remediation. It has no permission to change workloads.

[Compare the original Go design with the three tools that replace custom logic](third-party/README.md)

## What we build and what we reuse

| Color | Ownership | Responsibility |
| --- | --- | --- |
| 🔵 Blue | Our code | Correlate incidents, investigate, store and display reports |
| 🟢 Green | Third-party software | Collect metrics, evaluate rules, diagnose Kubernetes resources and chart metrics |
| 🟠 Amber | Managed services | Persist application data and optionally generate AI explanations |

```mermaid
flowchart TB
    subgraph Tools["Third-party tools on K3s"]
        K[Kubernetes API] --> S[kube-state-metrics]
        S --> P[(Prometheus and alert rules)]
        N[Node Exporter] --> P
        K --> D[K8sGPT CLI]
        P --> G[Grafana OSS]
    end
    J[Kubernetes CronJob] -->|Every 10 minutes| M[Incident manager]
    P -->|Current alerts and 15-minute history| M
    M -->|New actionable episode| I[Collect evidence and investigate]
    D -->|Targeted diagnostic JSON| I
    P -->|Incident metrics| I
    M <-->|Episodes| DB[(OCI Always Free MySQL)]
    I <-->|History and analysis| DB
    I <-->|Optional investigation| LLM[Configured AI provider]
    subgraph Web["Go dashboard Deployment"]
        UI[Dashboard] -->|View daily report| R[GetReport]
    end
    P -->|Daily aggregates| R
    R <-->|Read evidence and save report| DB
    DB -->|Saved reports and incidents| UI
    G -->|Embedded metrics| UI
    classDef ours fill:#dbeafe,stroke:#2563eb,color:#172554,stroke-width:2px
    classDef reuse fill:#dcfce7,stroke:#15803d,color:#14532d
    classDef managed fill:#fef3c7,stroke:#b45309,color:#78350f
    class M,I,R,UI ours
    class J,K,S,P,N,D,G reuse
    class DB,LLM managed
```

Arrows show data flow. The agent invokes the CLI on demand. The dashboard
embeds authenticated Grafana panels and reads reports directly from MySQL.
Grafana needs no database credentials.

## V1 schedule

Kubernetes schedules `*/10 * * * *` in UTC with `concurrencyPolicy: Forbid`.
The worker calls `incident.Manager.RunOnce` and exits. Persist state in MySQL
so retries can replay observations safely. No timer or reporting step is needed.

| Trigger | Work |
| --- | --- |
| Every 30 seconds | Prometheus scrapes targets and evaluates rules. |
| Every 10 minutes | Pull firing alerts, check coverage and reconcile incidents. |
| New actionable episode | Collect targeted evidence and optionally investigate. |
| Dashboard request | Retrieve a report for one completed UTC day. |

### Detect and investigate

Query current firing alerts and `ALERTS{alertstate="firing"}[15m]`. The five-minute
overlap helps catch brief alerts. Deduplicate by normalized identity and sample
time. A historical sample alone cannot establish that an incident is still open.
Missing coverage cannot establish recovery. Flag gaps after downtime.

Only Prometheus alerts open incidents. For a new episode, fetch related metrics and similar past incidents.
Run `k8sgpt analyze --output=json` without `--explain`. Store sanitized evidence
before requesting AI analysis. A scan describes the current cluster. A failure
that clears between scans without firing an alert may escape detection.

When AI is enabled, send only approved fields and relevant history. Exclude raw
logs, credentials and full objects. Enforce request and token budgets. Store each
incident's Markdown analysis once in `investigations.analysis`. Batch eligible episodes into at most one AI request per poll.
Severity changes alone do not trigger another investigation. A recurrence
after confirmed recovery starts a new episode.

### View a daily report on demand

1. Select a completed UTC date (default yesterday) and click **View daily report**.
   The dashboard sends an authenticated, CSRF-protected `POST /reports/daily`.
   Opening a page or viewing history only reads saved data.
2. Validate the date and return any existing report. For a new date, run
   `report.Service.GetReport` in `internal/web/report/get_report.go` in the dashboard process with a request deadline.
   Read the UTC interval from midnight inclusive to the next midnight exclusive.
3. Query Prometheus for readiness, restarts, CPU, memory, disk and scrape gaps.
   Include MySQL incidents overlapping the day, even if already resolved, and
   link existing investigations. Never rescan Kubernetes or rerun investigations.
4. Render a fixed Go template with Pod readiness and restart counts, average
   and peak CPU and memory usage, disk usage, and incident status at day end.
   Label gaps and expired metrics as incomplete. Missing samples are unknown,
   never zero. Show links to existing investigations even if analysis is pending.
   Reporting requires no AI credentials or model calls.
5. Save one snapshot per date. Coalesce concurrent requests for the same date
   within the process and return the stored winner on a duplicate insert.

**Example lesson.** A container restart count rises from two to three while the
Pod UID stays the same. Explain how the kubelet can restart a container within
a Pod. Compare the UID and restart history in Grafana with the current output of
`kubectl describe pod <pod> -n <namespace>`. The counter alone cannot establish
why the container exited. Use the termination reason when available.

This explanation belongs in a linked investigation. The report shows observed values.

## Capacity check

Start with one dashboard replica and a K3s-tuned [kube-prometheus-stack](https://github.com/prometheus-community/helm-charts/tree/main/charts/kube-prometheus-stack).
Verify targets, then observe per-node CPU, memory and Prometheus disk growth
through a full week of scheduled jobs. Check the server's control-plane headroom
and each small worker's allocatable memory before adding workloads or scaling.

## Dashboard and access

The dashboard is a separate Deployment using Go HTML templates and HTMX.
It shows report history, incident details and investigations. Sanitize rendered
Markdown. Serve Grafana through an authenticated same-origin route. Use a link
until embedding and session access have been tested. Email is deferred.

The agent and dashboard share Go storage code and separate database accounts.
Use verified TLS to the private MySQL endpoint outside K3s in the same VCN.
The worker writes incidents and investigations. Dashboard browsing stays
read-only. The report service uses a separate account with limited report
insert privileges as described in the [storage design](database/devops-agent.md).
Only the worker needs read-only Kubernetes diagnostic permissions. Keep credentials outside source control.

## Implementation budget

Target 1,000–2,000 handwritten lines including tests, SQL and deployment
configuration. Exclude dependencies, generated dashboards and documentation.
Validate ARM64 CLI packaging, read permissions, Grafana authentication and
monitoring resource usage on the OCI nodes before committing to rollout.
