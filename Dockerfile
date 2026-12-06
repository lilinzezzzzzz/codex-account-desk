FROM golang:1.26.4-alpine3.24 AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/codex-account-desk ./cmd/codex-account-desk

FROM alpine:3.24

RUN adduser -D -H -u 10001 app
WORKDIR /app
COPY --from=build /out/codex-account-desk /app/codex-account-desk
COPY frontend/static /app/frontend/static
COPY config/app.docker.json /app/config/app.docker.json
RUN mkdir -p /data /codex && chown -R app:app /data /codex /app

USER app
ENV CODEX_HOME=/codex
EXPOSE 43127

ENTRYPOINT ["/app/codex-account-desk"]
CMD ["--config", "/app/config/app.docker.json"]
