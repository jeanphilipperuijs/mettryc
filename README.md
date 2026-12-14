# mettryc

Because you need to view metrics from a terminal instead of browser...yuck

`mettryc` is a terminal dashboard for graphing Prometheus or Thanos range
queries. It displays a navigable plot for each returned time series and
refreshes the selected time range every 10 seconds.

## Run

```sh
go run ./cmd/mettryc \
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
color-coded legend and latest value for each line. The horizontal axis shows
sparse timezone-localized labels (`HH:MM`) spaced to fit the chart; it uses the
machine timezone by default or `--timezone` / `METTRYC_TIMEZONE` to select one.
Page size adapts to terminal width and height. Use the left/right arrow keys (or `p`/`n`) to switch
pages; `+`/`-` zooms the horizontal axis around the latest data, and `0`
returns to the full range. Press `h` to open the saved query history, then use
up/down or `j`/`k` and Enter to run a query. Resizing the terminal updates the
layout.

Queries are appended to `~/.mettryc_history`. Run `mettryc --history` to list
the saved queries, newest entries last.

## Configuration

### Highest to lowest precedence:

1. **CLI flags you explicitly pass**
2. **`METTRYC_` environment variables**
3. **YAML config values**
4. **Built-in defaults**

So a higher-priority value overrides a lower one. Unset CLI flags don’t override environment or config values. `--config PATH` only chooses which YAML file to read.

### Options

Set options with command-line flags, `METTRYC_` environment variables, or keys
in `$HOME/.mettryc.yaml`. Command-line flags take precedence over environment
variables, which take precedence over the YAML file and defaults.

| Setting | Required? | CLI argument | Environment variable | YAML key | Visibility |
| --- | --- | --- | --- | --- | --- |
| Prometheus or Thanos URL | Yes | `--url URL` | `METTRYC_URL` | `url` | Private if it reveals an internal endpoint or embeds credentials |
| PromQL query | Yes | `--query QUERY` | `METTRYC_QUERY` | `query` | May be private if it contains internal or tenant details |
| Series title label | No (default: `name`) | `--label LABEL` | `METTRYC_LABEL` | `label` | Public |
| Time range in hours | No (default: `2`) | `--hours HOURS` | `METTRYC_HOURS` | `hours` | Public |
| Maximum series per page | No (default: `32`; range: 1-32, limited by terminal size) | `--pagination N` | `METTRYC_PAGINATION` | `pagination` | Public |
| Overlay series in one chart | No (default: `true`) | `--merge` / `--merge=false` | `METTRYC_MERGE` | `merge` | Public |
| Chart colors | No (default: 32-color palette) | `--colors COLORS` | `METTRYC_COLORS` | `colors` | Public |
| Refresh interval | No (default: `10s`) | `--refresh DURATION` | `METTRYC_REFRESH` | `refresh` | Public |
| Chart timezone | No (default: `Local`) | `--timezone TIMEZONE` | `METTRYC_TIMEZONE` | `timezone` | Public |
| List query history | No | `--history` | Not supported | Not supported | Private if saved queries contain sensitive PromQL |
| Config file location | No (default: `$HOME/.mettryc.yaml`) | `--config PATH` | Not supported | Not supported | Private if the file contains private values |

`--config` selects a YAML file; it is not a setting inside that file. Protect
config files and environment variables containing private endpoint or query
details. The app has no separate username, password, or token setting. The
default palette provides 32 distinct colors; if you provide fewer colors, they
repeat for additional series. A 256-color terminal is recommended for the full
palette.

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

For example, save this as `example.yaml` to run a query:

```yaml
url: http://localhost:9090
query: "up"
label: job
hours: 3
```

Load it with `go run ./cmd/mettryc --config example.yaml`.

```sh
export METTRYC_URL=http://localhost:9090
export METTRYC_QUERY='sum by (job) (rate(prometheus_http_requests_total[5m]))'
export METTRYC_REFRESH=30s
```

Use `--config path/to/config.yaml` to load a different config file. Run
`mettryc --help` for all options or `mettryc --version` to show the embedded
version.

Press `q` or `Ctrl-C` to exit. The footer shows the last successful update,
query errors, and any warnings returned by the server. See
[examples.md](./examples.md) for more PromQL examples.

## Development and releases

The CLI entry point is in `cmd/mettryc`; the application implementation is in
`internal/mettryc`.

Run `make test` and `make vet` before submitting changes. See
[CONTRIBUTING.md](./CONTRIBUTING.md) for development guidance and
[RELEASING.md](./RELEASING.md) for the tagged GitHub release process.


There are some features not yet documented.
