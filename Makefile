-include .env

TARGET_OS ?= $(shell go env GOHOSTOS)
TARGET_ARCH ?= $(shell go env GOHOSTARCH)
BIN := build/$(TARGET_OS)-$(TARGET_ARCH)/switch2-wake$(if $(filter windows,$(TARGET_OS)),.exe)
.PHONY: build run test fmt fmt-check lint vuln check clean

build:
	GOOS=$(TARGET_OS) GOARCH=$(TARGET_ARCH) CGO_ENABLED=0 go build -trimpath -o "$(BIN)" .

run: export SWITCH_WAKE_TOKEN := $(SWITCH_WAKE_TOKEN)
run:
	go run . serve

test:
	go test -race ./...

fmt:
	go fmt ./...

fmt-check:
	@files=$$(gofmt -l .) || exit 1; \
	  if [ -n "$$files" ]; then echo "$$files"; echo "Run make fmt"; exit 1; fi

lint:
	golangci-lint run ./...
	GOOS=$(TARGET_OS) GOARCH=$(TARGET_ARCH) CGO_ENABLED=0 golangci-lint run ./...

vuln:
	GOOS=$(TARGET_OS) GOARCH=$(TARGET_ARCH) CGO_ENABLED=0 govulncheck ./...

check: fmt-check lint test vuln

clean:
	rm -f build/*/switch2-wake build/*/switch2-wake.exe
