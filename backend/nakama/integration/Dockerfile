FROM golang:1.25-alpine
WORKDIR /test
COPY go.mod go.sum ./
RUN go mod download
COPY internal/ internal/
COPY integration/ integration/
WORKDIR /test/integration
RUN go mod download all && go test -c -o /tmp/probe .
ENTRYPOINT ["/tmp/probe", "-test.run", "^TestCompose$", "-test.v", "-test.timeout", "90s"]
