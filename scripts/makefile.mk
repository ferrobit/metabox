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
ELECTRON_DIR := pkg/gui/runtime
ELECTRON_PLATFORMS := linux-amd64:linux-x64 windows-amd64:win32-x64
CURL := curl -fL --retry 3 --progress-bar
ENGINE := electron

COMMIT_FILE := scripts/commit.txt
COMMIT_RUN := scripts/commit.run
LIBRARIES := $(notdir $(wildcard lib/*))

all: prepare electron metabox metabox.exe commit

prepare:
	@if [ -f $(COMMIT_RUN) ]; then \
		echo "running $(COMMIT_RUN)"; \
		bash -ex $(COMMIT_RUN) && $(RM) $(COMMIT_RUN); \
	fi

metabox: prepare electron
	$(GO) build -ldflags "$(LDFLAGS)" -o $@ ./cmd/metabox

metabox.exe: prepare electron
	$(WINDRES) -I pkg/ports/windows -O coff -o $(WINDOWS_RESOURCES) pkg/ports/windows/metabox.rc
	CGO_ENABLED=1 GOOS=windows GOARCH=amd64 CC=$(WINCC) \
		$(GO) build -ldflags "$(LDFLAGS) -H windowsgui" -o $@ ./cmd/metabox

electron:
	@for pair in $(ELECTRON_PLATFORMS); do \
		directory=$(ELECTRON_DIR)/$${pair%%:*}; archive=electron-v$(ELECTRON_VERSION)-$${pair##*:}.zip; \
		find $$directory -maxdepth 1 -name 'electron-*.zip*' ! -name $$archive -delete; \
		if [ -f $$directory/$$archive ]; then continue; fi; \
		echo "downloading $$archive"; \
		$(CURL) -o $$directory/$$archive.part $(ELECTRON_URL)/$$archive && \
		mv $$directory/$$archive.part $$directory/$$archive || exit 1; \
	done

commit: metabox metabox.exe
	@for library in $(LIBRARIES); do \
		file=scripts/commit.$$library.txt; \
		if [ ! -f $$file ]; then \
			continue; \
		elif [ ! -e lib/$$library/.git ]; then \
			echo "lib/$$library is not a git repository, $$file is kept" >&2; \
		else \
			git -C lib/$$library add -A && git -C lib/$$library commit -F $(CURDIR)/$$file && \
				$(RM) $$file || exit 1; \
		fi; \
	done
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

run:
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
	$(MAKE) --no-print-directory -C $(SERIES_DIR) test

NODE := node
SHOTS :=

shots:
	$(NODE) scripts/uishots.js $(SHOTS)

samples:
	$(NODE) scripts/websamples.js

SERIES_DIR := lib/go-series
STRESS_DURATION := 24h
STRESS_DIR := /dev/shm
PROFILE_BENCH := Packed_Huge

stress:
	$(MAKE) --no-print-directory -C $(SERIES_DIR) stress STRESS_DURATION=$(STRESS_DURATION) \
		STRESS_DIR=$(STRESS_DIR)

profile:
	$(MAKE) --no-print-directory -C $(SERIES_DIR) profile PROFILE_BENCH='$(PROFILE_BENCH)'

clean:
	find . -type d -empty -delete
	$(RM) metabox metabox.exe $(WINDOWS_RESOURCES)
	$(RM) metabox_debug
	$(RM) metabox.log
	$(RM) metabox.dll metabox.h
	$(MAKE) --no-print-directory -C $(SERIES_DIR) clean

tidy:
	$(GO) mod tidy

vendor:
	$(GO) mod vendor

.PHONY: all prepare metabox metabox.exe electron commit run serve mql5 format mt5expert test shots samples \
	stress profile clean tidy vendor
