# DevOps Agent dependency guides

[Architecture](../devops-agent.md) · [Storage design](../database/devops-agent.md)

These notes explain the proposed runtime and installation tools. Examples assume the relevant component has been installed. The schedules are project choices.

## Follow a restart through the system

1. The [kubelet](k3s.md) restarts a container. The [API server](kubernetes-api.md) exposes its updated status.
2. [kube-state-metrics](kube-state-metrics.md) exports the counter. [Prometheus](prometheus.md) stores samples and evaluates rules. One restart may never trigger a rule.
3. If an alert fires, our worker asks [K8sGPT](k8sgpt.md) for current context. Two matching observations describe one incident.
4. Our worker writes the incident and hourly report to [MySQL](mysql.md). [Groq](groq.md) may add an explanation.
5. [HTMX](htmx.md) loads the report fragment. [Grafana](grafana.md) charts the metrics for the same period.

## Cluster and installation

| Component | Role |
| --- | --- |
| [K3s](k3s.md) | Runs the Kubernetes control plane and workloads on our OCI nodes. |
| [Kubernetes API](kubernetes-api.md) | Makes desired state and observed status available to cluster clients. |
| [Helm](helm.md) | Renders the monitoring chart into Kubernetes resources. |
| [kube-prometheus-stack](kube-prometheus-stack.md) | Packages the monitoring components, dashboards and default rules in one Helm release. |
| [Prometheus Operator](prometheus-operator.md) | Reconciles Kubernetes monitoring resources into running Prometheus instances and configuration. |

## Monitoring and diagnosis

| Component | Role |
| --- | --- |
| [kube-state-metrics](kube-state-metrics.md) | Translates Kubernetes API objects into Prometheus metrics about resource state. |
| [Node Exporter](node-exporter.md) | Exposes operating-system metrics from each monitored host. |
| [Prometheus](prometheus.md) | Scrapes samples, stores time series and evaluates the alert rules our agent consumes. |
| [Alertmanager](alertmanager.md) | Optionally groups and routes notifications after Prometheus detects an alert. |
| [K8sGPT](k8sgpt.md) | Runs Kubernetes diagnostics on demand and returns findings to our agent. |

## Dashboard

| Component | Role |
| --- | --- |
| [Grafana OSS](grafana.md) | Queries Prometheus and renders the metrics panels displayed in our dashboard. |
| [HTMX](htmx.md) | Updates part of a server-rendered report page using an HTTP response. |

## Managed services

| Component | Role |
| --- | --- |
| [OCI MySQL HeatWave](mysql.md) | Persists reports, incident episodes and investigation attempts outside K3s. |
| [Groq API](groq.md) | Optionally generates an explanation from a bounded set of incident evidence. |

Blue in mixed diagrams identifies our Go code. Green identifies third-party components. Single-system diagrams show internal mechanics.
