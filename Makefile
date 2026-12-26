BINARY     := projector
MODULE     := github.com/akyrey/projector
CMD        := ./cmd/projector
VERSION    ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS    := -X main.version=$(VERSION) -s -w

APP           := bin/Projector.app
MACOS_MIN     := 13.0
# Info.plist wants a plain version: v0.5.0 → 0.5.0, v0.4.0-3-gabc → 0.4.0.
APP_VERSION    = $(shell echo '$(VERSION)' | sed -E 's/^v//; s/-.*//; s/^[^0-9].*/0.0.0/')
# Architectures in the app; "arm64 amd64" makes a universal binary.
DESKTOP_ARCHS ?= $(shell go env GOARCH)
DESKTOP_ENV   := CGO_ENABLED=1 MACOSX_DEPLOYMENT_TARGET=$(MACOS_MIN) \
	CGO_CFLAGS=-mmacosx-version-min=$(MACOS_MIN) CGO_LDFLAGS=-mmacosx-version-min=$(MACOS_MIN)

.PHONY: all build desktop icon install test test-js test-race test-cover lint vet fmt clean help

## all: build the binary (default target)
all: build

## build: compile the binary to ./bin/projector
build:
	@mkdir -p bin
	go build -ldflags "$(LDFLAGS)" -o bin/$(BINARY) $(CMD)

## desktop: build bin/Projector.app (macOS; DESKTOP_ARCHS="arm64 amd64" for a universal app)
desktop:
	rm -rf $(APP)
	mkdir -p $(APP)/Contents/MacOS $(APP)/Contents/Resources
	for arch in $(DESKTOP_ARCHS); do \
		GOARCH=$$arch $(DESKTOP_ENV) go build -tags desktop -ldflags "$(LDFLAGS)" \
			-o bin/projector-desktop-$$arch $(CMD) || exit 1; \
	done
	lipo -create -output $(APP)/Contents/MacOS/$(BINARY) $(foreach arch,$(DESKTOP_ARCHS),bin/projector-desktop-$(arch))
	sed 's/@VERSION@/$(APP_VERSION)/g' packaging/macos/Info.plist > $(APP)/Contents/Info.plist
	cp packaging/macos/projector.icns $(APP)/Contents/Resources/projector.icns
	codesign --force --sign - $(APP)

## icon: re-render the app icons from packaging/icon/projector.svg (macOS + ImageMagick)
icon:
	packaging/icon/build.sh

## install: install the binary to $GOPATH/bin (or ~/go/bin)
install:
	go install -ldflags "$(LDFLAGS)" $(CMD)

## test: run all tests
test:
	go test ./...

## test-js: run the dashboard's frontend tests (needs node)
test-js:
	node internal/web/testdata/graph_test.js

## test-race: run tests with the race detector
test-race:
	go test -race ./...

## test-cover: run tests and output coverage report
test-cover:
	go test -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out
	@rm -f coverage.out

## vet: run go vet
vet:
	go vet ./...

## fmt: format all Go source files
fmt:
	gofmt -w -s .

## lint: run golangci-lint (must be installed separately)
lint:
	golangci-lint run ./...

## tidy: tidy and verify go.mod
tidy:
	go mod tidy
	go mod verify

## clean: remove build artifacts
clean:
	rm -rf bin/ coverage.out

## help: print this help
help:
	@grep -h '## ' $(MAKEFILE_LIST) | grep -v 'grep' | sed 's/## //'
