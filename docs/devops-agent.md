# DevOps Agent architecture

The agent produces one report per UTC hour, including healthy hours. It investigates
incidents and explains the evidence. It never changes cluster resources.

```mermaid
flowchart TB
    User[Dashboard user]
    subgraph OCI["OCI virtual cloud network"]
        subgraph Cluster["K3s cluster"]
            K[Kubernetes API]
            P[(Prometheus)]
            G[Grafana]
            subgraph Worker["Go agent · persistent Deployment · one replica"]
                W[Shared Informers]
                C[Local cache and recent changes]
                H[Hourly Go analyzer]
                I[Read-only investigator]
                R[Report generator]
                W --> C --> H
                H -->|Every hour| R
                H -->|New or changed incident| I
                I -->|Findings when available| R
            end
            subgraph Web["Separate dashboard Deployment"]
                UI[React UI]
                API[Go API]
                UI --> API
                E[Email scheduler · off by default]
                API -->|User opts in| E
            end
            K -->|List and Watch| W
            P -->|Hourly metrics| H
            P --> G
            UI -->|Open metrics| G
        end
        DB[(OCI Always Free MySQL HeatWave)]
        R -->|Reports and incident updates| DB
        I -->|Investigations| DB
        DB -->|History| H
        DB -->|Reports and details| API
        DB -->|Scheduled reports| E
    end
    User --> UI
    I -.->|Redacted evidence only| LLM[External LLM]
    LLM -.->|Possible causes| I
    E -.->|Only when enabled| Mail[Email service]
```

## Hourly workflow

1. Wait for the Informer caches to sync. Compare current state, observed changes
   and Prometheus metrics for the previous hour. Missing data means incomplete
   coverage. Never label an unobserved hour healthy.
2. Match findings by resource identity and rule. Reuse the open incident while
   the condition persists. Mark it resolved only after observing recovery.
3. Investigate new incidents or significant changes. Separate observations from
   hypotheses. If the model times out, publish the factual report with an
   investigation status and keep the incident available for retry.
4. Upsert the report by UTC hour so retries cannot create duplicate reports.
   The dashboard shows report history and incident details, with links to Grafana.
   Email requires an explicit schedule enabled in the UI.

## Storage and access

Use one managed [MySQL HeatWave DB system](https://docs.oracle.com/en-us/iaas/mysql-database/doc/overview-db-system.html)
outside K3s in the same VCN. Verify Always Free availability before provisioning.
Use the private endpoint with verified TLS and restrict database ingress to approved
workloads. Give the agent write access to its records and the dashboard read-only
access to those records. Keep database credentials out of Git and the browser.

| Table | Indexed fields | Flexible content |
| --- | --- | --- |
| reports | Unique UTC hour, status | Markdown summary, JSON metrics and incident IDs |
| incidents | ID, fingerprint, status, first and last seen | JSON resource details and evidence |
| investigations | ID, incident ID, creation time | JSON findings and recommendations, explanation text |

Prometheus owns time series. The Informer cache is volatile. A restart can lose
short-lived transitions between metric samples. V1 accepts this gap and has no
durable raw event log. A complete cluster outage also interrupts reporting.

Use a Kubernetes service account limited to reading monitored resources. The
dashboard needs no Kubernetes API permissions. Allowlist the fields sent to the
model and exclude credentials, raw logs and full object payloads. Neither the
model nor the dashboard receives shell access or remediation tools.
