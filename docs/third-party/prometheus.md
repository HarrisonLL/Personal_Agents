# Prometheus

[Prometheus upstream](https://prometheus.io/docs/prometheus/latest/storage/) · [Guide index](README.md)

**Original design.** Prometheus supplied metrics while our Go worker buffered changes and evaluated health rules.

**Current design.** We reuse Prometheus rule evaluation and firing history. The worker can skip its own event queue for sampled conditions. It still decides when enough evidence exists to resolve an incident.

## From scrape to firing alert

Each metric name and label set identifies a series. Incoming samples enter the active head and are protected by a write-ahead log. Prometheus periodically writes blocks to disk and compacts them. The WAL supports local crash recovery. It cannot recover a lost disk.

```mermaid
flowchart TD
    T[Scrape targets] --> H[Active series and WAL]
    H --> B[Persistent blocks]
    H --> Q[PromQL engine]
    B --> Q
    Q --> R[Periodic rule evaluation]
    R --> A[ALERTS series]
    A --> W[Our Go worker]
    classDef ours fill:#dbeafe,stroke:#2563eb,color:#172554
    classDef reuse fill:#dcfce7,stroke:#15803d,color:#14532d
    class W ours
    class T,H,B,Q,R,A reuse
```

## Why look back 15 minutes every 10 minutes?

A rule with a `for` duration stays pending until its condition persists long enough. Suppose it fires at 10:01 and clears at 10:04. The worker polls at 10:00 and 10:10. Both instant checks miss it. At 10:10 the worker requests the firing samples from the preceding 15 minutes.

```promql
ALERTS{alertstate="firing"}[15m]
```

The next poll at 10:20 overlaps the first by five minutes. Reuse the incident identity and sample times so a repeated sample cannot create a new episode. Historical samples establish that the alert fired. Check current state separately before declaring recovery.

**Check coverage.** Compare current alerts, target health and expected sample availability. A missing target can also produce an empty result. See [alerting rules](https://prometheus.io/docs/prometheus/latest/configuration/alerting_rules/) and [query basics](https://prometheus.io/docs/prometheus/latest/querying/basics/).
