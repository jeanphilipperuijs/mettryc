#/bin/bash
go run ./cmd/mettryc \
  --url http://localhost:9090 \
  --query 'sum by (job) (rate(prometheus_http_requests_total[5m]))' \
  --label job \
  --hours 2