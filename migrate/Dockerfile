FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -mod=readonly -trimpath -ldflags="-s -w" -o /bin/migrate ./cmd/migrate

FROM alpine:3.20
RUN apk --no-cache add ca-certificates
COPY --from=builder /bin/migrate /migrate
COPY migrations /migrations
ENV MIGRATIONS_PATH=/migrations
ENTRYPOINT ["/migrate"]
