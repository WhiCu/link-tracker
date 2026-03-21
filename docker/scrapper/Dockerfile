# Builder
FROM golang:1.25-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY api api
COPY cmd cmd
COPY pkg pkg
COPY internal internal
COPY config config
COPY Makefile Makefile
RUN apk add --no-cache make && CGO_ENABLED=0 make build

# Runtime
FROM gcr.io/distroless/static-debian12:nonroot AS runtime

WORKDIR /src

COPY --from=builder /src/bin/ /src/bin/
COPY config/ /src/config/
COPY migrations/ /src/migrations/

EXPOSE 8080


ENTRYPOINT ["/src/bin/scrapper"]
