FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download || true
COPY . .
ARG VERSION=dev
RUN CGO_ENABLED=0 go build \
    -ldflags "-s -w -X main.version=${VERSION}" \
    -o /out/gitlab-mcp-server ./cmd/server

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/gitlab-mcp-server /usr/local/bin/gitlab-mcp-server
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/gitlab-mcp-server"]
