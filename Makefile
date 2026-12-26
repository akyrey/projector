BINARY     := projector
MODULE     := github.com/akyrey/projector
CMD        := ./cmd/projector
VERSION    ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS    := -X main.version=$(VERSION) -s -w

APP           := bin/Projector.app
APP_ZIP        = bin/projector-app_$(APP_VERSION)_macos.zip
MACOS_MIN     := 13.0
# Info.plist wants a plain version: v0.5.0 → 0.5.0, v0.4.0-3-gabc → 0.4.0.
APP_VERSION    = $(shell echo '$(VERSION)' | sed -E 's/^v//; s/-.*//; s/^[^0-9].*/0.0.0/')
# Architectures in the app; "arm64 amd64" makes a universal binary.
DESKTOP_ARCHS ?= $(shell go env GOARCH)
DESKTOP_ENV   := CGO_ENABLED=1 MACOSX_DEPLOYMENT_TARGET=$(MACOS_MIN) \
	CGO_CFLAGS=-mmacosx-version-min=$(MACOS_MIN) CGO_LDFLAGS=-mmacosx-version-min=$(MACOS_MIN)

.PHONY: all build build-cli web desktop desktop-zip deb icon install test test-web check-web e2e test-race test-cover lint vet fmt clean help

## all: build the binary (default target)
all: build

web/node_modules: web/package.json web/package-lock.json
	cd web && npm ci
	@touch web/node_modules

## web: build the dashboard's frontend into web/build (needs node)
web: web/node_modules
	cd web && npm run build

## build: compile the binary, with the dashboard, to ./bin/projector (needs node)
build: web
	@mkdir -p bin
	go build -tags embedui -ldflags "$(LDFLAGS)" -o bin/$(BINARY) $(CMD)

## build-cli: compile the binary without the dashboard's page
build-cli:
	@mkdir -p bin
	go build -ldflags "$(LDFLAGS)" -o bin/$(BINARY) $(CMD)

## desktop: build bin/Projector.app (macOS; DESKTOP_ARCHS="arm64 amd64" for a universal app)
desktop: web
	rm -rf $(APP)
	mkdir -p $(APP)/Contents/MacOS $(APP)/Contents/Resources
	for arch in $(DESKTOP_ARCHS); do \
		GOARCH=$$arch $(DESKTOP_ENV) go build -tags 'embedui desktop' -ldflags "$(LDFLAGS)" \
			-o bin/projector-desktop-$$arch $(CMD) || exit 1; \
	done
	lipo -create -output $(APP)/Contents/MacOS/$(BINARY) $(foreach arch,$(DESKTOP_ARCHS),bin/projector-desktop-$(arch))
	sed 's/@VERSION@/$(APP_VERSION)/g' packaging/macos/Info.plist > $(APP)/Contents/Info.plist
	cp packaging/macos/projector.icns $(APP)/Contents/Resources/projector.icns
	codesign --force --sign - $(APP)

## desktop-zip: zip bin/Projector.app for a release (macOS)
desktop-zip: desktop
	rm -f $(APP_ZIP)
	ditto -c -k --keepParent $(APP) $(APP_ZIP)
	@echo $(APP_ZIP)

## deb: build the app's package in bin/ (Ubuntu/Debian; needs libgtk-4-dev, libwebkitgtk-6.0-dev, dpkg-dev)
deb: web
	CGO_ENABLED=1 go build -tags 'embedui desktop' -ldflags "$(LDFLAGS)" -o bin/projector-desktop $(CMD)
	packaging/linux/build-deb.sh $(VERSION) bin/projector-desktop bin

## icon: re-render the app icons from packaging/icon/projector.svg (macOS + ImageMagick)
icon:
	packaging/icon/build.sh

## install: install the binary to $GOPATH/bin (or ~/go/bin)
install: web
	go install -tags embedui -ldflags "$(LDFLAGS)" $(CMD)

## test: run all tests
test:
	go test ./...

## test-web: run the frontend's unit tests (needs node)
test-web: web/node_modules
	cd web && npm test

## check-web: type-check the frontend (needs node)
check-web: web/node_modules
	cd web && npm run check -- --fail-on-warnings

## e2e: run the browser tests against `projector serve` (needs node)
e2e: build
	cd web && npx playwright test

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
	rm -rf bin/ web/build/ coverage.out

## help: print this help
help:
	@grep -h '## ' $(MAKEFILE_LIST) | grep -v 'grep' | sed 's/## //'
