# prometui

`prometui` is a terminal dashboard for graphing Prometheus or Thanos range
queries. It displays a navigable plot for each returned time series and
refreshes the selected time range every 10 seconds.

## Run

```sh
go run . \
  --url http://localhost:9090 \
  --query 'sum by (job) (rate(prometheus_http_requests_total[5m]))' \
  --label job \
  --hours 2
```

Use the Prometheus HTTP API base URL for `--url` (for example,
`https://thanos.example.com`). The query is evaluated at one-minute intervals.
If a returned series does not have the selected label, its full label set is
used as its plot title.

The dashboard displays one series at a time so each graph uses the full
terminal width. If a query returns multiple series, use the left/right arrow
keys (or `p`/`n`) to switch between them. The graph samples the full requested
time range to fit the terminal width.

Press `q` or `Ctrl-C` to exit. The footer shows the last successful update,
query errors, and any warnings returned by the server.

## Configuration

Options can be passed as flags, set in `$HOME/.promdash.yaml`, or supplied as
environment variables. Flags take precedence over environment variables and
the config file.

```yaml
url: http://localhost:9090
query: sum by (job) (rate(prometheus_http_requests_total[5m]))
label: job
hours: 2
```

```sh
export PROMETUI_URL=http://localhost:9090
export PROMETUI_QUERY='sum by (job) (rate(prometheus_http_requests_total[5m]))'
```

Use `--config path/to/config.yaml` to load a different config file. See
[examples.md](./examples.md) for more PromQL examples.