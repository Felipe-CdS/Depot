# check=error=true

# =============================================================================
# PROD-BUILD

FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS build-stage

COPY . /app
WORKDIR /app

RUN go mod download
RUN go mod verify

ARG TARGETOS
ARG TARGETARCH
ARG GIT_SHA
ARG GIT_TAG

RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -mod=mod -ldflags "-w -s -X main.GitShortSHA=${GIT_SHA} -X main.GitTag=${GIT_TAG}" -o ./tmp/depot ./cmd/depot/

# =============================================================================
# FINAL-IMAGE

FROM alpine:3.23 AS final-image

LABEL org.opencontainers.image.source=https://nugu.dev/depot

WORKDIR /app

COPY --from=build-stage /app/tmp/depot .

EXPOSE 3000
ENTRYPOINT ["/app/depot"]

