FROM golang:1.25-bookworm AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY connectors ./connectors
RUN CGO_ENABLED=0 go build -trimpath -o /out/ldap-http ./cmd/ldap-http

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates ldap-utils && rm -rf /var/lib/apt/lists/*
COPY --from=build /out/ldap-http /usr/local/bin/ldap-http
USER 65532:65532
ENV LDAP_HTTP_LISTEN_ADDR=:8080
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/ldap-http"]
