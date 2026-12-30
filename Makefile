# The steps of check run in order, also under make -j.
.NOTPARALLEL:

.PHONY: check fmt vet lint tidy test build deps tools

# check runs every step and stops at the first one that fails. A step
# only checks: it changes no file. All paths are relative, so that a
# checkout path with a space works.
check: fmt vet lint tidy test build deps

# fmt uses the gofmt of the Go version in go.mod. It skips folders whose
# name starts with a dot, as ./... does.
fmt:
	@echo '==> format (gofmt)'
	@gofmt=$$(go env GOROOT)/bin/gofmt; \
	files=$$(find . -name '.?*' -prune -o -name '*.go' \
		-exec "$$gofmt" -l {} +) || exit 1; \
	if [ -n "$$files" ]; then \
		printf 'not formatted, run gofmt -w on:\n%s\n' "$$files" >&2; \
		exit 1; \
	fi

vet:
	@echo '==> vet (go vet)'
	@go vet ./...

# lint never uses a golangci-lint from the PATH: it can be another
# version.
lint:
	@echo '==> lint (golangci-lint)'
	@[ -x bin/golangci-lint ] || { \
		echo 'bin/golangci-lint is missing, run: make tools' >&2; \
		exit 1; \
	}
	@bin/golangci-lint run

tidy:
	@echo '==> go.mod (go mod tidy -diff)'
	@go mod tidy -diff

test:
	@echo '==> tests with the race detector (go test -race)'
	@go test -race ./...

build:
	@echo '==> build (go build)'
	@go build -o /dev/null ./...

deps:
	@echo '==> no-network check (scripts/check-deps.sh)'
	@sh scripts/check-deps.sh

# tools installs the pinned check tools into bin/.
tools:
	@sh scripts/install-tools.sh
