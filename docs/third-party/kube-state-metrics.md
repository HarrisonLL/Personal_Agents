# kube-state-metrics

[kube-state-metrics upstream](https://github.com/kubernetes/kube-state-metrics) · [Guide index](README.md)

Translates Kubernetes API objects into Prometheus metrics about resource state.

## How a restart becomes a number

List/watch clients maintain a local view of selected resources. Metric generators translate fields from that view into labeled samples exposed at `/metrics`. Prometheus scrapes the endpoint and supplies the history.

For a container, the kubelet reports a restart count in Pod status. The exporter exposes `kube_pod_container_status_restarts_total` with identifying labels. Compare it with `kubectl get pods -A`. A Pod with multiple containers has multiple counters.

```promql
sum by (namespace, pod, container) (
  increase(kube_pod_container_status_restarts_total[1h])
)
```

Run this in Grafana Explore. Apply `increase` before aggregating so resets are handled per series. The result can be fractional because Prometheus extrapolates to window boundaries. A rise is evidence of a restart. Check termination reasons before attributing it to memory pressure.

**Blind spot.** A waiting reason that clears between scrapes can disappear. The counter may still increase. For node CPU and memory, use [Node Exporter](node-exporter.md).
