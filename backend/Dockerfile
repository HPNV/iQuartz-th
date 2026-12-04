FROM golang:1.24-alpine AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/stockflow .

FROM alpine:3.20

RUN adduser -D -u 10001 app

WORKDIR /app

COPY --from=build /out/stockflow ./stockflow
COPY --from=build /src/migration ./migration

USER app

EXPOSE 3000

HEALTHCHECK --interval=10s --timeout=3s --start-period=15s --retries=5 \
    CMD wget -qO- http://127.0.0.1:3000/health || exit 1

ENTRYPOINT ["./stockflow"]
