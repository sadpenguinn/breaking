FROM golang:1.25-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app
COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOEXPERIMENT=jsonv2 go build -a -installsuffix cgo -o main ./cmd/breaking

FROM alpine:latest

RUN apk --no-cache add ca-certificates
RUN adduser -D -s /bin/sh appuser

WORKDIR /root/
RUN mkdir -p deployments

COPY --from=builder /app/main .
COPY --from=builder /app/deployments/config.yaml ./deployments/config.yaml

RUN chown -R appuser:appuser .

USER appuser

EXPOSE 8080

CMD ["./main"]