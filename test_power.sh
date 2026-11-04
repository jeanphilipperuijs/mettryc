#/bin/bash
./build/prometui-linux_amd64 \
  --url http://localhost:9090 \
  --query 'up' \
  --label friendly_name \
  --hours 1