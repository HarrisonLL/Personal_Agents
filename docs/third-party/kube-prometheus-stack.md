# kube-prometheus-stack

[kube-prometheus-stack upstream](https://github.com/prometheus-community/helm-charts/tree/main/charts/kube-prometheus-stack) · [Guide index](README.md)

Packages the monitoring components, dashboards and default rules in one Helm release.

## What gets installed?

The chart combines custom resource definitions, an Operator, monitoring resources and optional dependencies such as Grafana and the exporters. Enabled resources depend on chart version and values.

```mermaid
flowchart TD
    H[Helm values and chart] --> O[Prometheus Operator]
    H --> M[Prometheus and monitor resources]
    H --> E[Exporters]
    H --> G[Grafana dashboards]
    M --> O
    O --> P[Managed Prometheus instance]
    P -->|Scrape| E
    G -->|Query| P
```

The chart supplies recipes. The [Operator](prometheus-operator.md) reconciles them and [Prometheus](prometheus.md) evaluates the resulting rules. Our Go worker reads the results.

**K3s check.** Inspect the Targets page before treating every down target as a node failure. A rule may assume a separately exposed control-plane endpoint. Confirm how the K3s server exposes that component before tuning the rule. Also check retention and disk headroom on the actual nodes.
