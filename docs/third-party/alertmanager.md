# Alertmanager

[Alertmanager upstream](https://prometheus.io/docs/alerting/latest/alertmanager/) · [Guide index](README.md)

Optionally groups and routes notifications after Prometheus detects an alert.

## Where notification state lives

Prometheus evaluates the condition. Alertmanager receives alert labels and annotations, walks a routing tree and groups related alerts for a receiver. A group wait lets related alerts arrive before the first notification. Subsequent group and repeat intervals limit delivery volume.

A silence suppresses matching notifications for a time. Inhibition can suppress secondary notifications while a related alert fires. For example, a node outage can explain many Pod failures.

**Why the worker queries Prometheus.** A silenced alert can still fire. Hourly reports need to include that evidence even when nobody receives a notification. We can leave outbound receivers disabled for V1.

**Try it.** If Alertmanager is installed, compare one firing alert in Prometheus with its group and suppression state in Alertmanager. A group is a delivery unit. The database tracks individual incident episodes.
