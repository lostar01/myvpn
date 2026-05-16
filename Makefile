SERVER_APP=myvpn-server
CLIENT_APP=myvpn-client
GOCACHE ?= $(CURDIR)/.cache/go-build
GOMODCACHE ?= $(CURDIR)/.cache/gomod
GOENV = GOCACHE=$(GOCACHE) GOMODCACHE=$(GOMODCACHE)

.PHONY: test build build-server build-client run-server run-client tidy

tidy:
	$(GOENV) go mod tidy

test:
	$(GOENV) go test ./...

build: build-server build-client

build-server:
	$(GOENV) go build -o bin/$(SERVER_APP) ./cmd/server

build-client:
	$(GOENV) go build -o bin/$(CLIENT_APP) ./cmd/client

run-server:
	MYVPN_CONFIG=./config.yaml $(GOENV) go run ./cmd/server

run-client:
	MYVPN_CONFIG=./config.client.yaml $(GOENV) go run ./cmd/client
