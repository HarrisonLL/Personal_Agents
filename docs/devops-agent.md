# DevOps Agent architecture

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
        C[Scheduled collector] --> M[Incident manager]
        M -->|New or materially changed| I[Investigation and redaction]
        M --> R[Hourly Markdown report]
        I -->|If available| R
    end
    P -->|Alerts and metrics| C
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

## Collection and reporting

| Cadence | Work |
| --- | --- |
| Every 30 seconds | Prometheus scrapes metrics and evaluates Kubernetes alert rules. |
| Every 5 minutes | The agent checks firing alerts and reconciles open incidents. |
| New incident | Run targeted K8sGPT diagnostics where supported. |
| Hourly | Run a broader diagnostic scan, review the previous hour of alerts and metrics, then upsert the report. |

1. Install a K3s-tuned [kube-prometheus-stack](https://github.com/prometheus-community/helm-charts/tree/main/charts/kube-prometheus-stack).
   Check scrape targets and exclude irrelevant control-plane rules. Prometheus
   replaces the custom Informer cache and workqueue for V1.
2. Run `k8sgpt analyze --output=json` without `--explain`. Merge matching
   findings into the same incident. Hourly scans also surface configuration
   issues that have no alert rule. Timestamp snapshot findings at observation.
3. Query historical firing samples of `ALERTS{alertstate="firing"}` to include
   alerts that cleared between polls. Compare with current state before opening
   or resolving an incident. A transient failure that never fired a rule and
   cleared between scans can be missed. Missing coverage makes a report incomplete
   and cannot establish recovery.
4. For new or materially changed incidents, optionally send one bounded request
   with sanitized evidence and relevant history. Enforce token and request caps.
   Keep credentials, raw logs and full objects out of prompts. Store the response
   once in `investigations.analysis` as plain-text Markdown. A disabled provider,
   timeout or exhausted quota must never block the factual report.
5. Render the previous UTC hour with a Go template. Upsert by hour so retries
   preserve the report ID. Healthy hours require no AI calls. A cluster outage
   interrupts the worker, so flag missing intervals when it restarts.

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
