# Makefile for Codeemanjaro (codee).
#
#   make          Increment ide/BUILD_COUNTER and build codee (same as make build)
#   make deb      Increment ide/BUILD_COUNTER and build .deb packages into dist/
#                 Options: ARCH=amd64,arm64 MAINTAINER="Name <email>"
#   make vet      Run go vet on all packages
#   make clean    Remove the built executable and the dist directory

# Debian architectures to package, comma-separated.
ARCH ?= amd64

# Package maintainer; empty uses the default of the deb tool.
MAINTAINER ?=

.PHONY: all build deb vet clean

all: build

build:
	go run ./tools/build

deb:
	go run ./tools/deb -arch $(ARCH) $(if $(MAINTAINER),-maintainer "$(MAINTAINER)")

vet:
	go vet ./...

clean:
	go clean
	rm -rf dist
