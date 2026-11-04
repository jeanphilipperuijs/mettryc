#/bin/bash
go run . \
  --url http://localhost:9090 \
  --query 'up' \
  --label job \
  --hours 2

./build/prometui-linux_amd64 \
  --url http://localhost:9090 \
  --query "up" \
  --label friendly_name \
  --hours 6 
