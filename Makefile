ifneq (,$(wildcard .tools/go/bin/go))
export PATH := $(CURDIR)/.tools/go/bin:$(PATH)
export GOPATH := $(CURDIR)/.tools/gopath
export GOCACHE := $(CURDIR)/.tools/cache
endif

.PHONY: build test install
build:
	go build -buildvcs=false -o bin/aif ./cmd/aif

test:
	go test -buildvcs=false ./...
	go -C aif/rules test -buildvcs=false ./...
	go vet -buildvcs=false ./...

.PHONY: check
check: build
	bin/aif validate
	bin/aif check

install:
	go install -buildvcs=false ./cmd/aif

VERSION ?= dev
export VERSION
.PHONY: release test-install
release:
	sh scripts/release.sh

test-install: release
	sh scripts/test-install.sh
