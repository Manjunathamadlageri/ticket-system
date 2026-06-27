# --- Build stage ---
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Dependencies are vendored in the vendor/ directory, so the build does not
# need network access to a module proxy. Copy everything (including go.mod,
# go.sum, and vendor/) and build straight from there.
COPY . .

# Static binary, no CGO, smaller and portable across base images.
# -mod=vendor is the default here since a vendor/ dir is present, but it's
# spelled out explicitly to make the intent unambiguous.
RUN CGO_ENABLED=0 GOOS=linux go build -mod=vendor -o /ticket-system .

# --- Runtime stage ---
FROM alpine:3.20

# Certs needed if the binary ever makes outbound HTTPS calls; harmless otherwise.
RUN apk add --no-cache ca-certificates

WORKDIR /app
COPY --from=builder /ticket-system /app/ticket-system

EXPOSE 8080

ENTRYPOINT ["/app/ticket-system"]
