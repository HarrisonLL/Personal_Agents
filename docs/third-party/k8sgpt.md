# K8sGPT

[K8sGPT upstream](https://github.com/k8sgpt-ai/k8sgpt) · [Guide index](README.md)

**Original design.** We would write a Go analyzer for each resource type and failure condition.

**Current design.** We invoke K8sGPT for a new incident and run a broader scan hourly. Our worker still decides whether two findings describe the same incident.

## What runs without an LLM?

The CLI selects analyzers, reads Kubernetes resources and checks resource-specific conditions. A Pod analyzer can inspect container waiting states. Other analyzers can inspect relationships such as a Service and its backends. The result describes what the scan could see.

```mermaid
flowchart TD
    W[Our collector] -->|Invoke CLI| A[K8sGPT analyzers]
    K[Kubernetes API] -->|Read objects| A
    A -->|JSON findings| M[Our incident manager]
    P[Prometheus alerts] --> M
    M -->|New or changed| I[Our investigation code]
    classDef ours fill:#dbeafe,stroke:#2563eb,color:#172554
    classDef reuse fill:#dcfce7,stroke:#15803d,color:#14532d
    class W,M,I ours
    class A,K,P reuse
```

```sh
k8sgpt analyze --filter=Pod --namespace=default --output=json
```

This example narrows the scan to Pods in one namespace. Our worker omits `--explain` and controls any AI request separately. A scan alone consumes no model requests in this design.

**Try it.** Compare the JSON with Pod status in the same namespace. If a container recovered before the scan, use historical Prometheus evidence. A permissions error, timeout or invalid result marks coverage incomplete. Avoid storing whole diagnostic payloads because error text can contain sensitive values.
