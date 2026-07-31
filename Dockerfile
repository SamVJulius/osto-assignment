FROM golang:1.25-alpine AS builder

WORKDIR /app

# Install necessary packages (including make if needed)
RUN apk add --no-cache git make

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build the Go application
RUN go build -o /app/osto-cli ./cmd/cli/main.go

# Install golang-migrate CLI
RUN go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Use a lightweight alpine image for execution
FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/osto-cli .
COPY --from=builder /go/bin/migrate /usr/local/bin/migrate
COPY --from=builder /app/migrations ./migrations

# Wait-for-it script (or simple shell wait) can be used, 
# but docker-compose 'depends_on' condition 'service_healthy' handles it.
# We will use a script to run migrations and start the app
COPY ./scripts/start.sh ./start.sh
RUN chmod +x ./start.sh

CMD ["./start.sh"]
