# The steps of check run in order, also under make -j.
.NOTPARALLEL:

.PHONY: check fmt vet lint tidy test build deps test-short workflows \
	snapshot sites-build tools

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

# test-short is the test run of the macOS job on GitHub.
test-short:
	@echo '==> short tests (go test -short)'
	@go test -short ./...

# workflows checks the files of GitHub Actions. It is not a part of check.
workflows:
	@for tool in actionlint zizmor; do \
		[ -x bin/$$tool ] || { \
			echo "bin/$$tool is missing, run: make tools" >&2; \
			exit 1; \
		}; \
	done
	@echo '==> workflow files (actionlint)'
	@bin/actionlint
	@echo '==> workflow files (zizmor)'
	@bin/zizmor --offline --strict-collection .

# snapshot builds the files of a release into dist/ and checks them. It
# publishes nothing. It hides each token that GoReleaser reads, so a pass
# shows that the dry run needs none.
snapshot:
	@echo '==> release setup (goreleaser check)'
	@[ -x bin/goreleaser ] || { \
		echo 'bin/goreleaser is missing, run: make tools' >&2; \
		exit 1; \
	}
	@bin/goreleaser check
	@echo '==> release dry run (goreleaser release --snapshot)'
	@env -u GITHUB_TOKEN -u GITLAB_TOKEN -u GITEA_TOKEN \
		-u HOMEBREW_TAP_TOKEN bin/goreleaser release --snapshot --clean
	@echo '==> release files (scripts/check-snapshot.sh)'
	@sh scripts/check-snapshot.sh

# sites-build builds the test site from nothing and replaces its files:
# the exports, the images, the secrets of each build, and the names. It
# needs Docker and the network. Run it when the site or a version changes.
sites-build:
	@echo '==> test sites (testsites/core/build.sh)'
	@sh testsites/core/build.sh

# tools installs the pinned check tools into bin/.
tools:
	@sh scripts/install-tools.sh
