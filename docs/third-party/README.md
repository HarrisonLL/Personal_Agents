# Which Go components can we skip?

[DevOps Agent architecture](../devops-agent.md)

The original design put a continuous Kubernetes watcher and a health analyzer
inside our Go worker. The revised design lets three tools do most of that work.
Two were already in the monitoring stack. We now use their output in the agent.

| Original Go implementation | What covers it now | What our worker still does |
| --- | --- | --- |
| Pod and Node Informers, object cache and status extraction | [kube-state-metrics](kube-state-metrics.md) watches resources and exposes selected fields as metrics. | Query the metrics we need and check coverage. |
| Event workqueue, recent-change buffer and time-based health checks | [Prometheus](prometheus.md) stores samples and evaluates alert rules over time. | Poll every 10 minutes with a 15-minute lookback. Use the samples to explain why a short-lived alert could disappear between checks. |
| Per-resource checks for Kubernetes failure reasons | [K8sGPT](k8sgpt.md) inspects current objects and returns diagnostic JSON. | Run targeted scans for new episodes, then match findings to incidents. |

## Example — a container keeps restarting

The original worker would compare successive Pod objects, queue the change and
run its own crash-loop rule. In the revised design, kube-state-metrics exposes
the restart counter and waiting reason. Prometheus evaluates the configured
rule. If it fires, the worker asks K8sGPT for current context and combines the
evidence into one incident.

**Trade-off.** A condition that clears between scrapes and leaves no observable
trace may be missed. A later diagnostic scan cannot reconstruct that transition.

We still own incident identity and recovery, optional AI investigation, on-demand daily
reports and the dashboard. The diagram colors distinguish our Go code (blue)
from reused tools (green).
