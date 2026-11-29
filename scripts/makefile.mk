GO := go

VERSION := 0.2.0
LOCALVERSION := $(shell git describe --dirty 2> /dev/null || echo $(VERSION))

LDFLAGS :=

MT5CC := x86_64-w64-mingw32-gcc
WINCC := x86_64-w64-mingw32-gcc
WINDRES := x86_64-w64-mingw32-windres
CLANG_FORMAT := clang-format

BUILD_DIR := $(abspath ../metabox-build)
ELECTRON_DIR := $(BUILD_DIR)/electron
ELECTRON_EMBED := pkg/gui/runtime
WINDOWS_RESOURCES := $(BUILD_DIR)/windows/metabox.syso
METABOX := $(BUILD_DIR)/metabox
METABOX_EXE := $(BUILD_DIR)/metabox.exe
METABOX_DLL := $(BUILD_DIR)/metabox.dll
METABOX_LOG := $(BUILD_DIR)/metabox.log

PORT := 8800
URL := http://localhost:$(PORT)/

ELECTRON_VERSION := 45.3.2
ELECTRON_URL := https://github.com/electron/electron/releases/download/v$(ELECTRON_VERSION)
ELECTRON_PLATFORMS := linux-amd64:linux-x64 windows-amd64:win32-x64
CURL := curl -fL --retry 3 --progress-bar
ENGINE := electron

COMMIT_FILE := scripts/commit.txt
COMMIT_RUN := scripts/commit.run
LIBRARIES := $(notdir $(wildcard lib/*))

all: prepare mql5 samples electron metabox metabox.exe mt5expert commit

prepare:
	@if [ -f $(COMMIT_RUN) ]; then \
		echo "running $(COMMIT_RUN)"; \
		bash -ex $(COMMIT_RUN) && $(RM) $(COMMIT_RUN); \
	fi

# NOTE: The Electron archives live in $(BUILD_DIR), outside the project. `go build -overlay`
# shows them to go:embed as files of $(ELECTRON_EMBED)/<goos>-<goarch>.
define write_overlay
@mkdir -p $(BUILD_DIR); \
	entries=""; \
	for pair in $(ELECTRON_PLATFORMS); do \
		platform=$${pair%%:*}; archive=electron-v$(ELECTRON_VERSION)-$${pair##*:}.zip; \
		if [ -f $(ELECTRON_DIR)/$$platform/$$archive ]; then \
			entries="$$entries,\"$(CURDIR)/$(ELECTRON_EMBED)/$$platform/$$archive\":"; \
			entries="$$entries\"$(ELECTRON_DIR)/$$platform/$$archive\""; \
		fi; \
	done; \
	printf '{"Replace":{%s}}\n' "$${entries#,}" > $(1)
endef

metabox: prepare mql5 samples electron
	$(call write_overlay,$(BUILD_DIR)/metabox.json)
	$(GO) build -overlay $(BUILD_DIR)/metabox.json -ldflags "$(LDFLAGS)" -o $(METABOX) ./cmd/metabox

# NOTE: Go takes a .syso file only from the package folder, so the external linker adds the
# resources instead.
metabox.exe: prepare mql5 samples electron
	$(call write_overlay,$(BUILD_DIR)/metabox.exe.json)
	@mkdir -p $(dir $(WINDOWS_RESOURCES))
	$(WINDRES) -I pkg/ports/windows -O coff -o $(WINDOWS_RESOURCES) pkg/ports/windows/metabox.rc
	CGO_ENABLED=1 GOOS=windows GOARCH=amd64 CC=$(WINCC) \
		$(GO) build -overlay $(BUILD_DIR)/metabox.exe.json \
		-ldflags "$(LDFLAGS) -H windowsgui -linkmode external -extldflags $(WINDOWS_RESOURCES)" \
		-o $(METABOX_EXE) ./cmd/metabox

electron:
	@for pair in $(ELECTRON_PLATFORMS); do \
		directory=$(ELECTRON_DIR)/$${pair%%:*}; archive=electron-v$(ELECTRON_VERSION)-$${pair##*:}.zip; \
		mkdir -p $$directory; \
		find $$directory -maxdepth 1 -name 'electron-*.zip*' ! -name $$archive -delete; \
		if [ -f $$directory/$$archive ]; then continue; fi; \
		echo "downloading $$archive"; \
		$(CURL) -o $$directory/$$archive.part $(ELECTRON_URL)/$$archive && \
		mv $$directory/$$archive.part $$directory/$$archive || exit 1; \
	done

commit: metabox metabox.exe mt5expert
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
	echo "metabox did not start, see $(METABOX_LOG):" >&2; cat $(METABOX_LOG) >&2; exit 1
endef

run:
	$(stop_metabox)
	$(MAKE) --no-print-directory metabox
	nohup $(METABOX) --engine $(ENGINE) > $(METABOX_LOG) 2>&1 &
	$(wait_metabox)

serve:
	$(stop_metabox)
	$(MAKE) --no-print-directory metabox
	nohup $(METABOX) --serve > $(METABOX_LOG) 2>&1 &
	$(wait_metabox)

mql5: prepare
	$(GO) run ./cmd/mql5gen
	$(GO) run ./cmd/mql5constants
	$(MAKE) --no-print-directory format

format:
	find . -path ./vendor -prune -o -type f \( -name '*.mqh' -o -name '*.mql' -o -name '*.mq5' \) \
		-print0 | xargs -0 -r $(CLANG_FORMAT) -i --style=file

mt5expert: prepare mql5
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=1 GOOS=windows GOARCH=amd64 CC=$(MT5CC) \
		$(GO) build -buildmode=c-shared -ldflags "$(LDFLAGS)" -o $(METABOX_DLL) ./cmd/mt5expert

test: prepare
	$(GO) test -cover ./...
	$(MAKE) --no-print-directory -C $(SERIES_DIR) test

NODE := node
SHOTS :=

shots:
	$(NODE) scripts/uishots.js $(SHOTS)

samples: prepare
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
	$(RM) $(METABOX) $(METABOX_EXE) $(METABOX_DLL) $(BUILD_DIR)/metabox.h $(METABOX_LOG)
	$(RM) $(WINDOWS_RESOURCES) $(BUILD_DIR)/metabox.json $(BUILD_DIR)/metabox.exe.json
	$(RM) metabox_debug
	$(MAKE) --no-print-directory -C $(SERIES_DIR) clean

tidy:
	$(GO) mod tidy

vendor:
	$(GO) mod vendor

.PHONY: all prepare metabox metabox.exe electron commit run serve mql5 format mt5expert test shots samples \
	stress profile clean tidy vendor
