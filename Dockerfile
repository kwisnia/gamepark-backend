FROM golang:1.27-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/gamepark-api ./cmd/api
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/migrate ./scripts/migrate.go
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/create-achievements ./scripts/create_achievements.go
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/seed-dev-data ./scripts/seed_dev_data.go
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/scrape-database ./scripts/scrape_database.go

FROM alpine:3.21

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /out/gamepark-api /app/gamepark-api
COPY --from=builder /out/migrate /app/migrate
COPY --from=builder /out/create-achievements /app/create-achievements
COPY --from=builder /out/seed-dev-data /app/seed-dev-data
COPY --from=builder /out/scrape-database /app/scrape-database
COPY scripts/database /app/scripts/database

RUN mkdir -p /data/uploads

EXPOSE 8080

CMD ["/app/gamepark-api"]
