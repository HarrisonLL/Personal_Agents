# Grafana OSS

[Grafana OSS upstream](https://grafana.com/docs/grafana/latest/datasources/prometheus/) · [Guide index](README.md)

Queries Prometheus and renders the metrics panels displayed in our dashboard.

## From a time picker to a line chart

The browser resolves dashboard variables and requests a time range. Grafana's Prometheus data source translates panel queries into instant or range requests. Prometheus evaluates PromQL. Grafana turns the returned series into data frames, applies panel transformations and renders the visualization.

**Try it.** In Explore, graph `up` for the last hour. Open Query Inspector and compare the request interval and returned labels with the scrape configuration. A graph step controls evaluation spacing. It does not change the scrape schedule.

## What the dashboard embeds

Our Go server renders report text from MySQL. A metrics panel loads separately through Grafana and requires its own authorized session. Grafana has no need for MySQL credentials here. If Grafana is unavailable, reports remain readable.

Start with a dashboard link. Test the authenticated same-origin route, frame policy and session expiry before enabling an iframe. See [sharing and embedding](https://grafana.com/docs/grafana/latest/dashboards/share-dashboards-panels/).
