```bash
go run main.go \
    --url http://localhost:9090 \
    --query 'up' \
    --label instance

go run main.go --url "http://localhost:9090" \
    --query 'up' \
    --label client_id

go run main.go --url "http://localhost:9090" \
    --query 'up' \
    --label realm