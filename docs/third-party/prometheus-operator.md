# Prometheus Operator

[Prometheus Operator upstream](https://prometheus-operator.dev/docs/getting-started/design/) · [Guide index](README.md)

Reconciles Kubernetes monitoring resources into running Prometheus instances and configuration.

## Trace a missing target

The controller watches custom resources. A Prometheus resource describes the desired instance. The Operator manages its StatefulSet and builds configuration from selected monitors and rules. Prometheus uses Kubernetes service discovery to find current endpoints.

Follow the selectors in order.

1. Does the Prometheus namespace selector include the namespace containing the ServiceMonitor?
2. Does the Prometheus service monitor selector match that monitor's labels?
3. Does the ServiceMonitor select the target Service in the correct namespace?
4. Does its endpoint port match the Service port **name**, and are there ready backends?

**Try it.** Inspect `kubectl get prometheus,servicemonitor -A` and `kubectl get services,endpointslices -A`. A missing target suggests a selection or discovery problem. A listed target with `up == 0` suggests a failed scrape. Check the target error before opening an application incident.
