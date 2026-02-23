
# ---------------------- Builder -----------------------------------------

FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# API
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o api ./cmd/api

#Migrate
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o migrate ./cmd/migrate

#Scheduler
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o scheduler ./cmd/scheduler

#Worker
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o worker ./cmd/worker

# ---------------------- Final ------------------------------------------

FROM alpine:3.19

WORKDIR /app

RUN apk add --no-cache ca-certificates

# Copy binaries
COPY --from=builder /app/api .
COPY --from=builder /app/migrate .

# Copy migrations dir
COPY migrations ./migrations

EXPOSE 8080