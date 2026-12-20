SHELL := /bin/sh

# tool prefers the pinned binary of `make tools` in bin/ over the PATH.
# The path stays relative, so a checkout path with a space still works.
tool = $(or $(wildcard bin/$(1)),$(1))
GOLANGCI_LINT := $(call tool,golangci-lint)

# The steps of check run in order, also under make -j.
.NOTPARALLEL:

.PHONY: check fmt vet lint tidy test test-race test-memory build deps \
	tools snapshot

# check runs every step, fast to slow, and stops at the first failure.
# vet, lint, and deps run once per release target, then once with the
# host's default environment, cgo included (scripts/each-target.sh).
check: fmt vet lint tidy test build deps

# fmt checks the .go files of every build tag in the folders that ./...
# walks: it skips folders whose name starts with . or _, testdata, and
# bin/ and dist/, and files whose name starts with . or _.
fmt:
	@echo '==> gofmt -l (the .go files that ./... walks)'
	@out=$$(find . \( -type d \( -name '.?*' -o -name '_*' -o -name testdata \
		-o -path ./bin -o -path ./dist \) -prune \) -o \
		\( -type f -name '*.go' ! -name '.*' ! -name '_*' \
		-exec gofmt -l {} + \)) || { printf '%s\n' "$$out"; exit 1; }; \
	if [ -n "$$out" ]; then \
		printf '%s\n' "$$out"; \
		echo 'gofmt: the files above are not formatted'; \
		exit 1; \
	fi

vet:
	@echo '==> go vet ./... (each release target and the host)'
	@sh scripts/each-target.sh go vet ./...

lint:
	@echo '==> golangci-lint run (each release target and the host)'
	@sh scripts/each-target.sh $(GOLANGCI_LINT) run

tidy:
	@echo '==> go mod tidy -diff'
	@go mod tidy -diff

# test runs the -race tests, then the memory tests without -race. CI
# runs each of the two in its own job (Q-002).
test: test-race test-memory

# The -race run of cmd/wanonymizer takes 7 to 10 minutes on the Linux CI
# runner, so it gets the 25-minute timeout of the CI test job.
test-race:
	@echo '==> go test -race -timeout 25m ./...'
	@go test -race -timeout 25m ./...

# The swept-table, the phone-cache, the users-first, the shop, the
# held-options, and the forms memory tests (M-008: the forms first pass,
# the post authors and legacy orders that are no form entry, an entry
# held past the hold's bound, and the entries' submitters) skip
# themselves under -race, where they are
# 10 to 20 times slower (the shop and options tests kept the -race run
# past go test's 10-minute limit on the macOS CI runner), so they run on
# their own without it (M-004 review F-39, M-009 D-02, M-005).
test-memory:
	@echo '==> go test (the swept-table, phone-cache, users-first, shop, held-options, and forms memory tests, without -race)'
	@go test -count=1 -timeout 20m -run '^(TestAnonymizeSweepsALargePluginTableInBoundedMemory|TestAnonymizeSweepsRepeatedTextsPastTheCacheBoundInBoundedMemory|TestAnonymizeSweepsALargeTableAfter50000UsersInBoundedMemory|TestAnonymizeFirstPassReadsTheShopsRulesAndOrderLinksInBoundedMemory|TestOptionsHeldOutputStaysUnderTheHeapLimit|TestAnonymizeFirstPassReadsTheFormDefinitionsInBoundedMemory|TestAnonymizePostsThatAreNoFormEntryHoldNoSubmitter|TestF34LegacyOrdersFirstPassStaysInBoundedMemory|TestAFormEntryHeldPastTheHoldBoundStaysInBoundedMemory|TestFormEntrySubmittersStayInBoundedMemory)$$' ./cmd/wanonymizer/

build:
	@echo '==> go build -o /dev/null ./...'
	@go build -o /dev/null ./...

deps:
	@echo '==> dependency check (each release target and the host)'
	@sh scripts/each-target.sh sh scripts/check-deps.sh

tools:
	@sh scripts/install-tools.sh

# snapshot builds the release locally into dist/ and publishes nothing.
snapshot:
	@$(call tool,goreleaser) release --snapshot --clean
