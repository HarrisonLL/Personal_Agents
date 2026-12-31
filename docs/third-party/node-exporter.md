# Node Exporter

[Node Exporter upstream](https://github.com/prometheus/node_exporter) · [Guide index](README.md)

Exposes operating-system metrics from each monitored host.

## What happens on a scrape?

A node-local process runs collectors that read kernel interfaces such as `/proc/stat`, `/proc/meminfo` and `/sys`. In a containerized installation, host mounts and namespace settings determine which system the collectors can see. The chart typically runs one exporter per eligible node as a DaemonSet.

CPU time is a cumulative counter per CPU and mode. To estimate non-idle CPU percentage over five minutes, run this in Grafana Explore.

```promql
100 * (1 - avg by (instance) (
  rate(node_cpu_seconds_total{mode="idle"}[5m])
))
```

The rate converts accumulated seconds to a fraction per second. Averaging across cores gives a host-level view. This cannot identify the responsible Pod.

**Try it.** Compare `count by (instance) (node_cpu_seconds_total{mode="idle"})` with each node's logical CPU count. Check the target labels before joining an instance address to a Kubernetes node name.
