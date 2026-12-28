REPO_ROOT := $(abspath $(dir $(lastword $(MAKEFILE_LIST))))
HARNESS := $(REPO_ROOT)/harness
GO := go -C $(HARNESS)

BENCH_LANG ?=
VER ?=
PROG ?=
PROFILE ?= verify

RUNNER_FLAGS := --profile $(PROFILE)
ifneq ($(BENCH_LANG),)
RUNNER_FLAGS += --lang $(BENCH_LANG)
endif
ifneq ($(VER),)
RUNNER_FLAGS += --ver $(VER)
endif
ifneq ($(PROG),)
RUNNER_FLAGS += --prog $(PROG)
endif

.PHONY: doctor plan pull-images fixtures verify bench bench-final compare resume report site serve clean test vet watchdog build-tools

doctor:
	$(GO) run ./cmd/bench-runner doctor

plan:
	$(GO) run ./cmd/bench-runner plan $(RUNNER_FLAGS)

pull-images:
	$(GO) run ./cmd/bench-runner pull-images

fixtures:
	$(GO) run ./cmd/bench-runner fixtures

verify:
	$(GO) run ./cmd/bench-runner verify $(RUNNER_FLAGS)

bench:
	$(GO) run ./cmd/bench-runner bench $(RUNNER_FLAGS)

bench-final:
	$(GO) run ./cmd/bench-runner bench-final $(RUNNER_FLAGS)

compare:
	$(GO) run ./cmd/bench-runner compare $(RUNNER_FLAGS)

resume:
	$(GO) run ./cmd/bench-runner resume

report:
	$(GO) run ./cmd/bench-runner report $(RUNNER_FLAGS)

site:
	$(GO) run ./cmd/bench-runner site --main

serve:
	python3 -m http.server 8765 --bind 127.0.0.1 --directory $(REPO_ROOT)/site

clean:
	$(GO) run ./cmd/bench-runner clean

test:
	$(GO) test -race ./...

vet:
	$(GO) vet ./...

build-tools:
	$(GO) build -o $(REPO_ROOT)/bin/bench-runner ./cmd/bench-runner
	$(GO) build -o $(REPO_ROOT)/bin/bench-watchdog ./cmd/bench-watchdog
	$(GO) build -o $(REPO_ROOT)/bin/bench-timer ./cmd/bench-timer

watchdog:
	$(GO) run ./cmd/bench-watchdog