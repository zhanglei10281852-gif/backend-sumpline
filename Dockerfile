# Build stage. The module has no dependencies outside the standard library, so the
# proxy is switched off and the toolchain is pinned to the one in the image: the
# build works with no network at all.
FROM golang:1.25 AS build
ENV CGO_ENABLED=0 GOOS=linux GOFLAGS=-trimpath GOPROXY=off GOTOOLCHAIN=local
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN gofmt -l . && go vet ./... && go test -count=1 ./...
RUN go build -ldflags="-s -w" -o /out/sumpline ./cmd/sumpline

# Run stage. Nothing but the binary is needed, and it runs unprivileged.
FROM scratch AS run
COPY --from=build /out/sumpline /sumpline
USER 65532:65532
ENTRYPOINT ["/sumpline"]
CMD ["help"]
