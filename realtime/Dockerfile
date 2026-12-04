FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY third_party ./third_party
COPY realtime ./realtime
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/realtime ./realtime

FROM alpine:3.20
RUN apk add --no-cache ca-certificates && adduser -D -u 10001 app
COPY --from=build /out/realtime /realtime
USER app
ENV PORT=8080
EXPOSE 8080
ENTRYPOINT ["/realtime"]
