# ---- build ----------------------------------------------------------------
FROM golang:1.23-alpine AS build

WORKDIR /src

# Dependencies first, so the layer is cached between builds.
COPY go.mod ./
COPY third_party ./third_party

COPY main.go ./
COPY internal ./internal
COPY public ./public

# CGO off + -s -w: one static binary, no libc, no runtime dependencies.
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/zendrift .

# ---- run ------------------------------------------------------------------
FROM alpine:3.20

RUN apk add --no-cache ca-certificates && adduser -D -u 10001 app
COPY --from=build /out/zendrift /zendrift

USER app
ENV PORT=8080
EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=3s CMD wget -qO- "http://127.0.0.1:${PORT}/api/health" >/dev/null || exit 1
ENTRYPOINT ["/zendrift"]
