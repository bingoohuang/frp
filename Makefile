export PATH := $(PATH):`go env GOPATH`/bin
export GO111MODULE=on

VER_PKG := github.com/bingoohuang/ngg/ver
appVersion ?= 1.0.0
goVersion := $(shell go version | sed 's/go version //; s/ /_/')
# e.g. 2026-12-31T10:37:01+0800
buildTime := $(shell date +%FT%T%z)
repoUrl := $(shell git remote -v | head -1 | awk '{print $$2}')
repoPath := $(shell url='$(repoUrl)'; if [ -n "$$url" ]; then echo "$$url" | sed -E 's%^(git@[^:]+|https?://[^/]+)(.*\.git)$$%\2%'; else echo Unset; fi)
gitCommit := $(shell [ -f git.commit ] && cat git.commit || git log -1 --format=format:'%h_%aI_%an_%s')
gitBranch := $(shell [ -f git.branch ] && cat git.branch || git branch --show-current)
gitInfo := $(subst ',,$(subst ",,$(gitBranch)_$(gitCommit)))
buildHost := $(shell hostname)
buildIP := $(shell (hostname -I 2>/dev/null || ifconfig -a | grep inet | grep -v inet6 | grep -v 127.0.0.1 | awk '{print $$2}') | head -1)
buildCI := $(if $(BUILD_TAG),$(BUILD_TAG),Unknown)

LDFLAGS := -s -w \
	-X '$(VER_PKG).AppVersion=$(appVersion)' \
	-X '$(VER_PKG).BuildTime=$(buildTime)' \
	-X '$(VER_PKG).GoVersion=$(goVersion)' \
	-X '$(VER_PKG).GitCommit=$(gitInfo)' \
	-X '$(VER_PKG).BuildHost=$(buildHost)' \
	-X '$(VER_PKG).BuildIP=$(buildIP)' \
	-X '$(VER_PKG).BuildCI=$(buildCI)' \
	-X '$(VER_PKG).RepoPath=$(repoPath)'
# Preserve an explicit environment override for the benchmark runner's own tag detection.
bench bench-e2e-quick bench-e2e: NOWEB_TAG := $(NOWEB_TAG)
NOWEB_TAG = $(shell [ ! -d web/frps/dist ] || [ ! -d web/frpc/dist ] || [ ! -d web/fost/dist ] && echo ',noweb')
FRP_COMPAT_BASELINE_COUNT ?= 8
FRP_COMPAT_FLOOR_VERSION ?= 0.61.0

.PHONY: web web-ci frps-web frpc-web fost-web frps frpc fost bench bench-compare bench-e2e-quick bench-e2e e2e-compatibility-smoke e2e-compatibility e2e-compatibility-floor

all: env fmt web build

build: frps frpc fost

env:
	@go version

web: frps-web frpc-web fost-web

web-ci:
	cd web && npm ci && npm run lint:check --workspace frps && npm run lint:check --workspace frpc && npm run lint:check --workspace fost && npm run test:unit && npm run build --workspace frps && npm run build --workspace frpc && npm run build --workspace fost

frps-web:
	$(MAKE) -C web/frps build

frpc-web:
	$(MAKE) -C web/frpc build

fost-web:
	$(MAKE) -C web/fost build

fmt:
	go fmt ./...

fmt-more:
	gofumpt -l -w .

gci:
	gci write -s standard -s default -s "prefix(github.com/fatedier/frp/)" ./

vet:
	go vet -tags "$(NOWEB_TAG)" ./...

frps:
	env CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -tags "frps$(NOWEB_TAG)" -o bin/frps ./cmd/frps

frpc:
	env CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -tags "frpc$(NOWEB_TAG)" -o bin/frpc ./cmd/frpc

fost:
	env CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -tags "frpc$(NOWEB_TAG)" -o bin/fost ./cmd/fost

test: gotest

gotest:
	go test -tags "$(NOWEB_TAG)" -v --cover ./assets/...
	go test -tags "$(NOWEB_TAG)" -v --cover ./cmd/...
	go test -tags "$(NOWEB_TAG)" -v --cover ./client/...
	go test -tags "$(NOWEB_TAG)" -v --cover ./server/...
	go test -tags "$(NOWEB_TAG)" -v --cover ./pkg/...
	go test -tags "$(NOWEB_TAG)" -v --cover ./test/e2e/framework/...
	go test -tags "$(NOWEB_TAG)" -v --cover ./test/e2e/pkg/...
	go test -tags "$(NOWEB_TAG)" -v --cover ./test/e2e/mock/...
	go test -tags "$(NOWEB_TAG)" -v --cover -run '^TestBaselineWireProtocolSupport$$' ./test/e2e/compatibility

bench:
	./hack/run-bench.sh

bench-compare:
	./hack/run-bench.sh --compare "$(OLD)" "$(NEW)" $(BENCHSTAT_ARGS)

bench-e2e-quick:
	./hack/run-bench-e2e.sh --mode=quick

bench-e2e:
	./hack/run-bench-e2e.sh --mode=docker

e2e:
	./hack/run-e2e.sh

e2e-trace:
	DEBUG=true LOG_LEVEL=trace ./hack/run-e2e.sh

e2e-compatibility-smoke: build
	FRP_COMPAT_BASELINE_COUNT=1 ./hack/run-e2e-compatibility.sh

e2e-compatibility: build
	FRP_COMPAT_BASELINE_COUNT="$(FRP_COMPAT_BASELINE_COUNT)" ./hack/run-e2e-compatibility.sh

e2e-compatibility-floor: build
	FRP_COMPAT_BASELINE_VERSIONS="$(FRP_COMPAT_FLOOR_VERSION)" ./hack/run-e2e-compatibility.sh

e2e-compatibility-last-frpc:
	if [ ! -d "./lastversion" ]; then \
		TARGET_DIRNAME=lastversion ./hack/download.sh; \
	fi
	FRPC_PATH="`pwd`/lastversion/frpc" ./hack/run-e2e.sh
	rm -r ./lastversion

e2e-compatibility-last-frps:
	if [ ! -d "./lastversion" ]; then \
		TARGET_DIRNAME=lastversion ./hack/download.sh; \
	fi
	FRPS_PATH="`pwd`/lastversion/frps" ./hack/run-e2e.sh
	rm -r ./lastversion

alltest: vet gotest e2e
	
clean:
	rm -f ./bin/frpc
	rm -f ./bin/frps
	rm -f ./bin/fost
	rm -rf ./lastversion
	rm -rf ./.cache
	rm -rf ./.compat
