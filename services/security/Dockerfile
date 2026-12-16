# Build from the repo root: docker build -f services/security/Dockerfile .
FROM --platform=$BUILDPLATFORM golang:1.26 AS build
ARG TARGETOS TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /out/security ./services/security/cmd/security

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/security /security
EXPOSE 8080
ENTRYPOINT ["/security"]
