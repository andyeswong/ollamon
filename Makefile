# ollamon build targets.
# The agent needs CGO (NVML); the hub is pure Go.
VERSION ?= 0.1.0
LDFLAGS := -s -w -X main.version=$(VERSION)
BIN := bin

.PHONY: all agent hub test vet clean docker-hub

all: agent hub

agent:
	CGO_ENABLED=1 go build -ldflags="$(LDFLAGS)" -o $(BIN)/ollamon-agent ./cmd/agent

hub:
	CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o $(BIN)/ollamon-hub ./cmd/hub

test:
	go test ./...

vet:
	go vet ./...

docker-hub:
	docker build -f Dockerfile.hub -t ollamon-hub:$(VERSION) .

clean:
	rm -rf $(BIN)
