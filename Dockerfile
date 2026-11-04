FROM golang:1.27-trixie AS builder

WORKDIR /app

COPY ./go.* /app/
COPY ./main.go /app/

RUN go build -trimpath -o /app/mettryc .
#RUN make build
FROM scratch
COPY --from=builder /app/mettryc /usr/bin/mettryc
ENTRYPOINT ["/usr/bin/mettryc"]
