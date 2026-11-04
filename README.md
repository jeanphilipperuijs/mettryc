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
  --hours 2 \
  --pagination 4 \
  --merge \
  --colors cyan,yellow,green,magenta \
  --refresh 30s
```

Use the Prometheus HTTP API base URL for `--url` (for example,
`https://thanos.example.com`). The query is evaluated at one-minute intervals.
If a returned series does not have the selected label, its full label set is
used as its plot title.

The dashboard overlays series in a full-width graph by default, with a
color-coded legend and latest value for each line. Page size adapts to
terminal width and height. Use the left/right arrow keys (or `p`/`n`) to
switch pages; resizing the terminal updates the layout.

## Options

| Flag | Default | Description |
| --- | --- | --- |
| `--pagination` | `8` | Maximum series per page (1-8); the terminal may fit fewer. |
| `--merge` | `true` | Overlay series in one chart. Set `--merge=false` for separate plots. |
| `--colors` | `cyan,yellow,green,magenta,red,blue,208,201` | Comma-separated color names or terminal color numbers (0-255). |
| `--refresh` | `10s` | Refresh interval as a Go duration, such as `30s` or `1m`. |

These settings can also be set in the YAML config or with `PROMETUI_` environment
variables, for example `PROMETUI_REFRESH=30s`.
Run `prometui --help` for all options or `prometui --version` to show the
embedded version.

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
pagination: 8
merge: true
colors: cyan,yellow,green,magenta,red,blue,208,201
refresh: 10s
```

```sh
export PROMETUI_URL=http://localhost:9090
export PROMETUI_QUERY='sum by (job) (rate(prometheus_http_requests_total[5m]))'
export PROMETUI_REFRESH=30s
```

Use `--config path/to/config.yaml` to load a different config file. See
[examples.md](./examples.md) for more PromQL examples.

## Development and releases

Run `make test` and `make vet` before submitting changes. See
[CONTRIBUTING.md](./CONTRIBUTING.md) for development guidance and
[RELEASING.md](./RELEASING.md) for the tagged GitHub release process.