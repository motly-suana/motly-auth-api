FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/motly-auth-api ./cmd/server

# Start as root so cmd/server can chown root-mounted persistent volumes
# (e.g. Railway's root:root 0755 /data mount) to 65532:65532, then immediately
# drop privileges to nonroot (65532:65532) before binding the HTTP port.
FROM gcr.io/distroless/static-debian12
COPY --from=build /out/motly-auth-api /motly-auth-api
# Keep the Go heap small for 256 MB free-tier machines.
ENV PORT=8080 GOMEMLIMIT=48MiB
EXPOSE 8080
ENTRYPOINT ["/motly-auth-api"]
