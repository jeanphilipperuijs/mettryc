```bash
go run ./cmd/mettryc \
    --url http://localhost:9090 \
    --query 'up' \
    --label instance

go run ./cmd/mettryc --url "http://localhost:9090" \
    --query 'up' \
    --label client_id

go run ./cmd/mettryc --url "http://localhost:9090" \
    --query 'up' \
    --label realm