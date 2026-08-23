FROM golang:1.26.5
WORKDIR /workspace
ENV GOPROXY=https://proxy.golang.org,direct
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build ./...
