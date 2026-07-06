# Telos — один образ на все бинари (api, bot, dump, seed) + goose для миграций.
# Какой процесс запускать — решает command в docker-compose.yml.

FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/telos-api  ./cmd/telos-api  \
 && CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/telos-bot  ./cmd/telos-bot  \
 && CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/telos-dump ./cmd/telos-dump \
 && CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/telos-seed ./cmd/telos-seed
RUN GOBIN=/out CGO_ENABLED=0 go install github.com/pressly/goose/v3/cmd/goose@v3.24.1

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=build /out/ /usr/local/bin/
COPY migrations    /app/migrations
ENV TELOS_PARAMS=/app/params.yaml
COPY params.yaml $TELOS_PARAMS
CMD ["telos-api"]
