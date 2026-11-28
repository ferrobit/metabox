GO := go

VERSION := 0.2.0
LOCALVERSION := $(shell git describe --dirty 2> /dev/null || echo $(VERSION))

LDFLAGS :=

MT5CC := x86_64-w64-mingw32-gcc
WINCC := x86_64-w64-mingw32-gcc
WINDRES := x86_64-w64-mingw32-windres
WINDOWS_RESOURCES := cmd/metabox/metabox_windows_amd64.syso
CLANG_FORMAT := clang-format

PORT := 8800
URL := http://localhost:$(PORT)/

ELECTRON_VERSION := 45.3.2
ELECTRON_URL := https://github.com/electron/electron/releases/download/v$(ELECTRON_VERSION)
ELECTRON_DIR := dist/electron
ELECTRON_PLATFORMS := linux-amd64:linux-x64 windows-amd64:win32-x64
CURL := curl -fL --retry 3 --progress-bar
UNZIP := bsdtar -xf
ZIP := bsdtar -a -cf
ENGINE := electron

COMMIT_FILE := scripts/commit.txt
COMMIT_RUN := scripts/commit.run

all: prepare metabox metabox.exe electron commit

prepare:
	@if [ -f $(COMMIT_RUN) ]; then \
		echo "running $(COMMIT_RUN)"; \
		bash -ex $(COMMIT_RUN) && $(RM) $(COMMIT_RUN); \
	fi

metabox: prepare
	$(GO) build -ldflags "$(LDFLAGS)" -o $@ ./cmd/metabox

metabox.exe: prepare
	$(WINDRES) -I ports/windows -O coff -o $(WINDOWS_RESOURCES) ports/windows/metabox.rc
	CGO_ENABLED=1 GOOS=windows GOARCH=amd64 CC=$(WINCC) \
		$(GO) build -ldflags "$(LDFLAGS) -H windowsgui" -o $@ ./cmd/metabox

electron:
	@for pair in $(ELECTRON_PLATFORMS); do \
		platform=$${pair%%:*}; archive=electron-v$(ELECTRON_VERSION)-$${pair##*:}.zip; \
		if [ "$$(cat $(ELECTRON_DIR)/$$platform/version 2> /dev/null)" = "$(ELECTRON_VERSION)" ]; then \
			continue; \
		fi; \
		echo "downloading $$archive"; \
		mkdir -p $(ELECTRON_DIR) && \
		$(CURL) -o $(ELECTRON_DIR)/$$archive $(ELECTRON_URL)/$$archive && \
		$(RM) -r $(ELECTRON_DIR)/$$platform && mkdir -p $(ELECTRON_DIR)/$$platform && \
		(cd $(ELECTRON_DIR)/$$platform && $(UNZIP) ../$$archive) && \
		$(RM) $(ELECTRON_DIR)/$$archive || exit 1; \
	done

dist: metabox metabox.exe electron
	$(RM) -r dist/metabox-linux-amd64 dist/metabox-windows-amd64 dist/metabox-windows-amd64.zip
	mkdir -p dist/metabox-linux-amd64 dist/metabox-windows-amd64
	cp metabox dist/metabox-linux-amd64/
	cp -a $(ELECTRON_DIR)/linux-amd64 dist/metabox-linux-amd64/electron
	cp metabox.exe dist/metabox-windows-amd64/
	cp -a $(ELECTRON_DIR)/windows-amd64 dist/metabox-windows-amd64/electron
	cd dist && $(ZIP) metabox-windows-amd64.zip metabox-windows-amd64

commit: metabox metabox.exe electron
	@if [ -f $(COMMIT_FILE) ]; then \
		git add -A && git commit -F $(COMMIT_FILE) && $(RM) $(COMMIT_FILE); \
	fi

define stop_metabox
	pkill -x metabox || true
	@for attempt in $$(seq 50); do pgrep -x metabox > /dev/null || break; sleep 0.1; done
endef

define wait_metabox
	@for attempt in $$(seq 50); do \
		sleep 0.1; \
		pgrep -x metabox > /dev/null || break; \
		if curl -s $(URL) | grep -q '<title>metabox</title>'; then \
			echo "metabox is running at $(URL)"; \
			exit 0; \
		fi; \
	done; \
	echo "metabox did not start, see metabox.log:" >&2; cat metabox.log >&2; exit 1
endef

run: electron
	$(stop_metabox)
	$(MAKE) --no-print-directory metabox
	nohup ./metabox --engine $(ENGINE) > metabox.log 2>&1 &
	$(wait_metabox)

serve:
	$(stop_metabox)
	$(MAKE) --no-print-directory metabox
	nohup ./metabox --serve > metabox.log 2>&1 &
	$(wait_metabox)

mql5:
	$(GO) run ./cmd/mql5gen
	$(GO) run ./cmd/mql5constants
	$(MAKE) --no-print-directory format

format:
	find . -path ./vendor -prune -o -type f \( -name '*.mqh' -o -name '*.mql' -o -name '*.mq5' \) \
		-print0 | xargs -0 -r $(CLANG_FORMAT) -i --style=file

mt5expert:
	CGO_ENABLED=1 GOOS=windows GOARCH=amd64 CC=$(MT5CC) \
		$(GO) build -buildmode=c-shared -ldflags "$(LDFLAGS)" -o metabox.dll ./cmd/mt5expert

test: prepare
	$(GO) test -cover ./...

NODE := node
SHOTS :=

shots:
	$(NODE) scripts/uishots.js $(SHOTS)

samples:
	$(NODE) scripts/websamples.js

STRESS_DURATION := 24h
STRESS_DIR := /dev/shm

stress:
	$(GO) test -race -v -timeout 0 -run TestStress ./pkg/database/series/latest \
		-args -stress.duration=$(STRESS_DURATION) -stress.dir=$(STRESS_DIR)

PROFILE_BENCH := Packed_Huge
PROFILE_DIR := profile

profile:
	install -d $(PROFILE_DIR)
	$(GO) test -run '^$$' -bench '$(PROFILE_BENCH)' -benchtime 3s -benchmem ./pkg/database/series/latest \
		-o $(PROFILE_DIR)/series.test -cpuprofile $(PROFILE_DIR)/cpu.prof \
		-memprofile $(PROFILE_DIR)/memory.prof
	$(GO) tool pprof -top -nodecount 25 $(PROFILE_DIR)/series.test $(PROFILE_DIR)/cpu.prof

clean:
	find . -type d -empty -delete
	$(RM) metabox metabox.exe $(WINDOWS_RESOURCES)
	$(RM) metabox_debug
	$(RM) metabox.log
	$(RM) metabox.dll metabox.h
	$(RM) -r $(PROFILE_DIR)

tidy:
	$(GO) mod tidy

vendor:
	$(GO) mod vendor

.PHONY: all prepare metabox metabox.exe electron dist commit run serve mql5 format mt5expert test shots samples \
	stress profile clean tidy vendor
