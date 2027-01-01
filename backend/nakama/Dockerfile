ARG NAKAMA_VERSION=3.32.1
FROM docker.io/heroiclabs/nakama-pluginbuilder:${NAKAMA_VERSION} AS builder
WORKDIR /go/src/legenz
COPY go.mod go.sum ./
RUN go mod download && go mod verify
COPY . .
RUN go test -mod=readonly ./... && go build -mod=readonly -trimpath -buildmode=plugin -o /tmp/legenz.so .

FROM docker.io/heroiclabs/nakama:${NAKAMA_VERSION}
COPY --from=builder /tmp/legenz.so /nakama/data/modules/legenz.so
COPY start.sh /nakama/start.sh
ENTRYPOINT ["tini", "--", "/bin/sh", "/nakama/start.sh"]
