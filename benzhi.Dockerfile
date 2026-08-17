FROM golang:1.23.12-bookworm
WORKDIR /workspace
ENV GOTOOLCHAIN=local CGO_ENABLED=0
COPY go.mod ./
RUN go mod download
COPY . .
RUN go test ./... -count=1 && go vet ./... && go build ./...
CMD ["bash"]
