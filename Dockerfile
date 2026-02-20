# Builder
FROM golang:1.25-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY cmd cmd
COPY pkg pkg
COPY internal internal
COPY config config
COPY Makefile Makefile

RUN apk add --no-cache make && make build

# Runtime
FROM alpine:3.21 AS runtime

WORKDIR /src

COPY --from=builder /src/bin/ /src/bin/
COPY config/ /src/config/

EXPOSE 8080

ENV PATH_CONFIG=/src/config/config.yaml

ENTRYPOINT ["/src/bin/bot"]
