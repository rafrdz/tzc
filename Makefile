BINARY := tzc
BIN_DIR := bin
PREFIX ?= $(HOME)/.local
DESTDIR ?=
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -X github.com/rafrdz/tzc/cmd.version=$(VERSION)

.DEFAULT_GOAL := build

.PHONY: build test vet fmt check install uninstall release clean

ifneq ($(filter release,$(MAKECMDGOALS)),)
override RELEASE_TAG := $(filter v%,$(MAKECMDGOALS))
ifneq ($(words $(MAKECMDGOALS)):$(words $(RELEASE_TAG)),2:1)
$(error Usage: make release v0.1.0)
endif
export RELEASE_TAG

# Consume the positional version argument as a Make goal.
v%:
	@:
endif

build:
	go build -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/$(BINARY) .

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w .

check: vet test
	@test -z "$$(gofmt -l .)" || { echo "Files need gofmt:"; gofmt -l .; exit 1; }

install:
	go build -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/$(BINARY) .
	install -d "$(DESTDIR)$(PREFIX)/bin"
	install -m 755 "$(BIN_DIR)/$(BINARY)" "$(DESTDIR)$(PREFIX)/bin/$(BINARY)"

uninstall:
	rm -f "$(DESTDIR)$(PREFIX)/bin/$(BINARY)"

release:
	@set -eu; \
	if ! printf '%s\n' "$$RELEASE_TAG" | grep -Exq 'v[01]\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)'; then \
		echo 'Expected a stable v0.x.y or v1.x.y release tag (e.g. make release v0.1.0).' >&2; exit 2; \
	fi; \
	status=$$(git status --porcelain --untracked-files=normal); \
	if [ -n "$$status" ]; then \
		echo 'Commit or remove working tree changes before releasing.' >&2; exit 1; \
	fi; \
	head=$$(git rev-parse HEAD); \
	refs=$$(git ls-remote --refs origin refs/heads/main "refs/tags/$$RELEASE_TAG"); \
	if ! printf '%s\n' "$$refs" | grep -Eq "^$${head}[[:space:]]+refs/heads/main$$"; then \
		echo 'Release requires HEAD to match main on origin.' >&2; exit 1; \
	fi; \
	if printf '%s\n' "$$refs" | grep -q '[[:space:]]refs/tags/'; then \
		echo "Tag $$RELEASE_TAG already exists on origin." >&2; exit 1; \
	fi; \
	remote=$$(git remote get-url origin); \
	gh release create "$$RELEASE_TAG" --repo "$$remote" --target "$$head" --generate-notes

clean:
	rm -rf $(BIN_DIR)
