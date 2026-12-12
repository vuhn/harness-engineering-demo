# Developer tasks of the api service. Run from this folder.
# mockgen is pinned by the `tool` line in go.mod.

# Interfaces to mock. Each gets <its folder>/mocks/<file>_mock.go (package mocks), beside the interface.
# Add the interface's source file here when a unit test needs to replace it.
MOCK_SOURCES := \
	domain/gateway/greeting_provider.go \
	usecase/greeter.go \
	usecase/helper/authorizer.go \
	handler/grpc/helper/validator_helper.go

MOCK_DIRS := $(sort $(foreach f,$(MOCK_SOURCES),$(dir $(f))mocks))

.PHONY: mock mock-check test

## mock: regenerate every gomock mock (never edit them by hand)
mock:
	@rm -rf $(MOCK_DIRS)
	@for src in $(MOCK_SOURCES); do \
		dir=$$(dirname $$src)/mocks; \
		go tool mockgen -typed -write_command_comment=false -source=$$src \
			-destination=$$dir/$$(basename $$src .go)_mock.go -package=mocks || exit 1; \
	done
	@echo "generated mocks in $(MOCK_DIRS)"

## mock-check: fail when the committed mocks differ from what `make mock` generates
mock-check:
	@before=$$(find $(MOCK_DIRS) -name '*_mock.go' 2>/dev/null | sort | xargs shasum 2>/dev/null | shasum); \
	$(MAKE) --no-print-directory mock >/dev/null; \
	after=$$(find $(MOCK_DIRS) -name '*_mock.go' | sort | xargs shasum | shasum); \
	if [ "$$before" != "$$after" ]; then echo "mocks were out of date and are regenerated: review and commit them" >&2; exit 1; fi; \
	echo "mocks are up to date"

## test: unit tests
test:
	go vet ./... && go test -count=1 ./...
