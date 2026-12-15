FROM golang:1.26-alpine AS build

WORKDIR /src

COPY go.mod go.sum ./
COPY --from=calccore . /packages/calccore
RUN go mod download

COPY . .

RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/ ./cmd/...

FROM alpine:3.22

RUN apk add --no-cache ca-certificates \
    && addgroup -S wellora \
    && adduser -S -G wellora -h /app wellora

WORKDIR /app

COPY --from=build /out/api /out/importer /out/migrate ./

USER wellora

EXPOSE 8080

HEALTHCHECK --interval=5s --timeout=3s --start-period=10s --retries=5 \
  CMD ["wget", "-q", "-O", "/dev/null", "http://127.0.0.1:8080/readyz"]

ENTRYPOINT ["/app/api"]
