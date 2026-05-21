FROM golang:1.22-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
COPY vendor ./vendor
COPY . .
ENV GOFLAGS=-mod=vendor
RUN CGO_ENABLED=0 go build -o /bin/sangam-server ./cmd/server
RUN CGO_ENABLED=0 go build -o /bin/sangam-migrate ./cmd/migrate

FROM debian:bookworm-slim
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /bin/sangam-server /bin/sangam-server
COPY --from=build /bin/sangam-migrate /bin/sangam-migrate
COPY migrations /migrations
ENV SANGAM_MIGRATIONS_PATH=/migrations
EXPOSE 8080
ENTRYPOINT ["/bin/sangam-server"]
