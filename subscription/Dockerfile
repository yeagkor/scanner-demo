FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -mod=readonly -trimpath -ldflags="-s -w" \
    -o /bin/app ./subscription/cmd/app

FROM alpine:3.20
RUN apk --no-cache add ca-certificates tzdata
RUN adduser -D -H appuser
USER appuser
WORKDIR /home/appuser

COPY --from=builder /bin/app ./app
COPY --chown=appuser:appuser subscription/config/config.yaml ./config/config.yaml

EXPOSE 50052
CMD ["./app", "--config", "config/config.yaml"]