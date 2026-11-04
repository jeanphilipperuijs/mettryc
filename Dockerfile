FROM golang:1.27-trixie AS builder

WORKDIR /app

COPY ./go.* /app/
COPY ./main.go /app/

RUN go build -o /app/main main.go
#RUN make build
FROM scratch
COPY --from=builder /app/main /usr/bin/prometui
ENTRYPOINT ["/usr/bin/prometui"]
