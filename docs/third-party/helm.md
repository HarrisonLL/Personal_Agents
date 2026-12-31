# Helm

[Helm upstream](https://helm.sh/docs/topics/charts/) · [Guide index](README.md)

Renders the monitoring chart into Kubernetes resources.

## From values to a release

A chart packages templates, default values and dependencies. Helm merges overrides with defaults and evaluates templates using the release name, namespace and cluster capabilities. An install or upgrade submits the resulting resources to Kubernetes and records release history.

For our [monitoring stack](kube-prometheus-stack.md), changing a value can render a custom resource that another controller turns into a running workload. Helm does not continuously reconcile that workload.

**Try it.** With a local copy of the selected chart and its dependencies, run `helm template monitoring ./kube-prometheus-stack --namespace monitoring`. Locate the Prometheus resource and inspect its selectors. Compare with `helm get manifest monitoring -n monitoring` after installation if those names match. Rendering alone cannot prove the scrape targets work.
