#/bin/bash
go run ./cmd/mettryc \
  --url http://localhost:9090 \
  --query 'up' \
  --label job \
  --hours 2

go run ./cmd/mettryc \
  --url http://localhost:9090 \
  --query "up" \
  --label friendly_name \
  --hours 6
