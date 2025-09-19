# Build stage
FROM golang:1.23.7 as builder

WORKDIR /app

ENV GOPROXY=direct
ENV GOSUMDB=off

COPY go.mod go.sum ./

RUN go mod download && go mod verify

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /app/pgmaveric ./cmd/main.go

# Release Stage
FROM alpine:latest

WORKDIR /

RUN apk add --no-cache postgresql postgresql-client postgresql-contrib

USER pgmaveric

COPY --from=builder /app/pgmaveric /usr/bin/pgmaveric

RUN chmod +x /usr/bin/pgmaveric

EXPOSE 5432

ENTRYPOINT ["/usr/bin/pgmaveric"]

