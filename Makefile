# FTP Manager Makefile

.PHONY: build-server build-agent build clean

export GOPROXY ?= https://goproxy.cn,direct

BINARY_SERVER := bin/ftpmanager-server
BINARY_AGENT  := bin/ftpmanager-agent

build-server:
	@mkdir -p bin
	go build -o $(BINARY_SERVER) ./cmd/server

build-agent:
	@mkdir -p bin
	go build -o $(BINARY_AGENT) ./cmd/agent

build: build-server build-agent

clean:
	rm -rf bin/
