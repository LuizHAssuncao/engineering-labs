FROM golang:1.25.7-bookworm
WORKDIR /app
COPY go.mod go.sum ./
RUN --mount=type=secret,id=ca_bundle,target=/etc/ssl/certs/ca-certificates.crt go mod download
COPY . .
RUN go build -o /usr/local/bin/ ./cmd/...
CMD ["api"]
