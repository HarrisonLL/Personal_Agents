# K3s

[K3s upstream](https://docs.k3s.io/architecture) · [Guide index](README.md)

Runs the Kubernetes control plane and workloads on our OCI nodes.

## Who restarts a failing process?

A server runs the API server, scheduler and controllers. K3s agents run the kubelet and container runtime. Servers normally run those node components too. A single server commonly uses SQLite. An HA installation can use embedded etcd or an external datastore. The reporting database is separate from cluster state.

```mermaid
flowchart TD
    D[Deployment controller] -->|Desired replicas| R[ReplicaSet controller]
    R -->|Create Pod via API| P[Pod]
    S[Scheduler] -->|Bind to node| P
    P --> K[Kubelet on selected node]
    K -->|Start or restart container| C[containerd]
```

A kubelet can restart a container inside the same Pod. If the Pod disappears, the ReplicaSet can create a replacement with a new UID. The distinction matters when grouping restarts into an incident.

**Try it.** Compare `kubectl get nodes -o wide` with `kubectl get pods -A -o wide`. Locate the reporting worker and its node. If that node goes offline, the agent itself may miss an hour.
