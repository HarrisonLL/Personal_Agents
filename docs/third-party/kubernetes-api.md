# Kubernetes API

[Kubernetes API upstream](https://kubernetes.io/docs/reference/using-api/api-concepts/) · [Guide index](README.md)

Makes desired state and observed status available to cluster clients.

## Following a changing collection

A client lists objects and records the collection's `resourceVersion`. It can then watch from that opaque cursor, applying additions, updates and deletions to its local view. A disconnected client can resume while history is available. If the server returns `410 Gone`, the client rebuilds the view and watches again.

```mermaid
sequenceDiagram
    participant C as Observer
    participant A as API server
    C->>A: List Pods
    A-->>C: Objects and resourceVersion
    C->>A: Watch from that version
    A-->>C: Modified Pod status
    C->>A: Reconnect with expired cursor
    A-->>C: 410 Gone
    C->>A: Relist and resume
```

A relist restores current state but may miss a failure that already cleared. [kube-state-metrics](kube-state-metrics.md) projects the observed state into metrics. A [K8sGPT](k8sgpt.md) scan inspects resources at scan time.

**Try it.** Run `kubectl get pods -A --watch` and observe an update. Compare the Pod UID and resource version before and after. Stop with Ctrl+C.
