# DevOps Agent architecture

## Purpose

- **Find incidents.** Detect failures, preserve evidence before it disappears,
  and track each episode through confirmed recovery.
- **Teach Kubernetes and distributed systems.** Use observed behavior to explain
  a mechanism, show the evidence behind the explanation and suggest a read-only
  check the reader can repeat.

A single Go worker records incidents and publishes one report per UTC hour, even
during healthy hours. A separate Go dashboard serves reports and investigations.
The agent can recommend remediation. It has no permission to change workloads.

[Compare the original Go design with the three tools that replace custom logic](third-party/README.md)

## What we build and what we reuse

| Color | Ownership | Responsibility |
| --- | --- | --- |
| 🔵 Blue | Our code | Schedule checks, correlate incidents, investigate, store and display reports |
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
    subgraph Agent["Our Go agent · one persistent replica"]
        C[Collector every 10 minutes] --> M[Incident manager]
        M -->|New or materially changed| I[Investigation and redaction]
        M -->|Persist incidents first| R[Hourly Markdown report]
        I -->|If available| R
    end
    P -->|Current alerts and 15-minute history| C
    P -->|Hourly aggregates| R
    D -->|Diagnostic JSON| C
    M <-->|Incident history| DB[(OCI Always Free MySQL)]
    R --> DB
    I -->|Plain-text analysis| DB
    I <-->|Optional API call| LLM[Groq]
    DB -->|Read only| UI[Our Go dashboard]
    G -->|Embedded metrics| UI
    classDef ours fill:#dbeafe,stroke:#2563eb,color:#172554,stroke-width:2px
    classDef reuse fill:#dcfce7,stroke:#15803d,color:#14532d
    classDef managed fill:#fef3c7,stroke:#b45309,color:#78350f
    class C,M,I,R,UI ours
    class K,S,P,N,D,G reuse
    class DB,LLM managed
```

Arrows show data flow. The agent invokes the CLI on demand. The dashboard
embeds authenticated Grafana panels and reads reports directly from MySQL.
Grafana needs no database credentials.

## V1 schedule

Use pull-based monitoring. The worker needs no Alertmanager webhook, custom
Informer cache or event queue. These are proposed intervals for a personal cluster.

| Cadence | Work |
| --- | --- |
| Every 30 seconds | Prometheus scrapes targets and evaluates alert rules. |
| Every 10 minutes | Poll current and historical firing alerts. Capture evidence and reconcile incidents. |
| On new incidents | Run targeted K8sGPT diagnostics where supported. |
| Once per poll if needed | Batch new or materially changed incidents into at most one bounded AI request. |
| Hourly | Run a broad K8sGPT scan and publish the previous UTC hour's report. |

### Detect and investigate

Query current firing alerts and `ALERTS{alertstate="firing"}[15m]`. The five-minute
overlap helps catch brief alerts. Deduplicate by normalized identity and sample
time. A historical sample alone cannot establish that an incident is still open.
Missing coverage cannot establish recovery. Flag gaps after downtime.

Run `k8sgpt analyze --output=json` without `--explain`. Store sanitized evidence
before requesting AI analysis. A scan describes the current cluster. A failure
that clears between scans without firing an alert may escape detection.

When AI is enabled, send only approved fields and relevant history. Exclude raw
logs, credentials and full objects. Enforce request and token budgets. Store each
incident's Markdown analysis once in `investigations.analysis`. Unchanged incidents
and healthy cycles need no new model calls.

### Publish and teach

At 01:00 UTC, finish collection and the broad scan first. Use observation times
to assign incidents to the hour from 00:00 inclusive to 01:00 exclusive. A new
finding first seen at 01:00 belongs to the next hour unless earlier evidence
places it in the previous hour.

| Report section | Source |
| --- | --- |
| Node and Pod readiness, restart counts, per-node CPU, memory and disk usage | Prometheus queries evaluated for the reporting hour |
| Change from the previous hour | Aggregates in the previous MySQL report |
| New, ongoing and recovered incidents, investigation links and status | MySQL incident and investigation records |
| Coverage | Expected six polls, completed checks, scrape gaps and scan errors |

Use a Go template and upsert by UTC hour. Keep healthy reports short. Mark missing
coverage incomplete. Publish even when an investigation is pending or the AI
provider is unavailable. The dashboard can show the eventual analysis separately.

**Example lesson.** A container restart count rises from two to three while the
Pod UID stays the same. Explain how the kubelet can restart a container within
a Pod. Compare the UID and restart history in Grafana with the current output of
`kubectl describe pod <pod> -n <namespace>`. The counter alone cannot establish
why the container exited. Use the termination reason when available.

Include this kind of explanation in the investigation prompt. Link to it from
the report. No dedicated learning table or hourly teaching call is needed.

## Capacity check

Start with one replica and a K3s-tuned [kube-prometheus-stack](https://github.com/prometheus-community/helm-charts/tree/main/charts/kube-prometheus-stack).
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
The agent writes reports, incidents and investigations. The dashboard reads
them without Kubernetes access. Limit diagnostic access to read-only Kubernetes
permissions. Keep credentials outside source control.

## Implementation budget

Target 1,000–2,000 handwritten lines including tests, SQL and deployment
configuration. Exclude dependencies, generated dashboards and documentation.
Validate ARM64 CLI packaging, read permissions, Grafana authentication and
monitoring resource usage on the OCI nodes before committing to rollout.
