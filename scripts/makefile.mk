SHELL := /bin/bash

GO := go

VERSION := 0.2.0
LOCALVERSION := $(shell git describe --dirty 2> /dev/null || echo $(VERSION))

LDFLAGS :=

MT5CC := x86_64-w64-mingw32-gcc
WINCC := x86_64-w64-mingw32-gcc
WINDRES := x86_64-w64-mingw32-windres
CLANG_FORMAT := clang-format

BUILD_NAME := ../metabox-build
BUILD_DIR := $(abspath $(BUILD_NAME))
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

# NOTE: `make V=1` also prints every command. Colors are on when the output is a terminal;
# `make COLOR=0` or the variable NO_COLOR turns them off.
V := 0
COLOR := $(shell if [ -t 2 ] && [ -z "$$NO_COLOR" ] && [ "$$TERM" != dumb ]; then echo 1; fi)

ifeq ($(COLOR),1)
C_STEP := \033[1;36m
C_OK := \033[1;32m
C_ERROR := \033[1;31m
C_INFO := \033[0;37m
C_DIM := \033[2m
C_OFF := \033[0m
endif

# NOTE: Every recipe line starts with these shell functions. `run <label> <command...>` prints
# the step, keeps the standard error of the command and shows it dimmed after a success or red
# after a failure, with the time the step took.
SAY := \
	step() { printf '$(C_STEP)▶ %s$(C_OFF)\n' "$$*"; }; \
	ok() { printf '$(C_OK)✔ %s$(C_OFF)\n' "$$*"; }; \
	info() { printf '$(C_INFO)  %s$(C_OFF)\n' "$$*"; }; \
	fail() { printf '$(C_ERROR)✘ %s$(C_OFF)\n' "$$*" >&2; }; \
	size() { du -h "$$1" | cut -f1 | sed 's/[KMG]$$/ &B/'; }; \
	run() { \
		local label=$$1 log status start=$$SECONDS; shift; \
		step "$$label"; \
		if [ "$(V)" = 1 ]; then printf '$(C_DIM)  %s$(C_OFF)\n' "$$*"; fi; \
		log=$$(mktemp); \
		if "$$@" 2> "$$log"; then \
			if [ -s "$$log" ]; then printf '$(C_DIM)'; sed 's/^/  /' "$$log"; printf '$(C_OFF)'; fi; \
			rm -f "$$log"; \
			printf '$(C_OK)✔ %s$(C_OFF)$(C_DIM) · %ss$(C_OFF)\n' "$$label" $$((SECONDS - start)); \
		else \
			status=$$?; \
			printf '$(C_ERROR)' >&2; sed 's/^/  /' "$$log" >&2; printf '$(C_OFF)' >&2; \
			rm -f "$$log"; \
			fail "$$label failed (exit $$status)"; \
			return $$status; \
		fi; \
	};

all: prepare mql5 samples electron metabox metabox.exe mt5expert commit
	@$(SAY) ok "Everything is built in $(BUILD_NAME)"

prepare:
	@$(SAY) if [ -f $(COMMIT_RUN) ]; then \
		run "Run $(COMMIT_RUN)" bash -ex $(COMMIT_RUN) && rm -f $(COMMIT_RUN); \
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
	@$(SAY) run "Build metabox for Linux" \
		$(GO) build -overlay $(BUILD_DIR)/metabox.json -ldflags "$(LDFLAGS)" -o $(METABOX) \
		./cmd/metabox && info "$(BUILD_NAME)/metabox, $$(size $(METABOX))"

# NOTE: Go takes a .syso file only from the package folder, so the external linker adds the
# resources instead.
metabox.exe: prepare mql5 samples electron
	$(call write_overlay,$(BUILD_DIR)/metabox.exe.json)
	@mkdir -p $(dir $(WINDOWS_RESOURCES))
	@$(SAY) run "Compile Windows resources" \
		$(WINDRES) -I pkg/ports/windows -O coff -o $(WINDOWS_RESOURCES) pkg/ports/windows/metabox.rc
	@$(SAY) run "Build metabox.exe for Windows" \
		env CGO_ENABLED=1 GOOS=windows GOARCH=amd64 CC=$(WINCC) \
		$(GO) build -overlay $(BUILD_DIR)/metabox.exe.json \
		-ldflags "$(LDFLAGS) -H windowsgui -linkmode external -extldflags $(WINDOWS_RESOURCES)" \
		-o $(METABOX_EXE) ./cmd/metabox && info "$(BUILD_NAME)/metabox.exe, $$(size $(METABOX_EXE))"

electron:
	@$(SAY) for pair in $(ELECTRON_PLATFORMS); do \
		directory=$(ELECTRON_DIR)/$${pair%%:*}; archive=electron-v$(ELECTRON_VERSION)-$${pair##*:}.zip; \
		mkdir -p $$directory; \
		find $$directory -maxdepth 1 -name 'electron-*.zip*' ! -name $$archive -delete; \
		if [ -f $$directory/$$archive ]; then \
			ok "Electron $(ELECTRON_VERSION) ($${pair##*:}) is already downloaded"; \
			continue; \
		fi; \
		step "Download Electron $(ELECTRON_VERSION) ($${pair##*:})"; \
		if $(CURL) -o $$directory/$$archive.part $(ELECTRON_URL)/$$archive && \
			mv $$directory/$$archive.part $$directory/$$archive; then \
			ok "Electron $(ELECTRON_VERSION) ($${pair##*:}), $$(size $$directory/$$archive)"; \
		else \
			fail "Electron $(ELECTRON_VERSION) ($${pair##*:}) was not downloaded"; \
			exit 1; \
		fi; \
	done

commit: metabox metabox.exe mt5expert
	@$(SAY) for library in $(LIBRARIES); do \
		file=scripts/commit.$$library.txt; \
		if [ ! -f $$file ]; then \
			continue; \
		elif [ ! -e lib/$$library/.git ]; then \
			fail "lib/$$library is not a git repository, $$file is kept"; \
		else \
			run "Commit lib/$$library: $$(head -n 1 $$file)" bash -c "git -C lib/$$library add -A && \
				git -C lib/$$library commit -q -F $(CURDIR)/$$file" && rm -f $$file || exit 1; \
		fi; \
	done
	@$(SAY) if [ -f $(COMMIT_FILE) ]; then \
		run "Commit: $$(head -n 1 $(COMMIT_FILE))" bash -c "git add -A && \
			git commit -q -F $(COMMIT_FILE)" && rm -f $(COMMIT_FILE); \
	else \
		info "No $(COMMIT_FILE), nothing to commit"; \
	fi

define stop_metabox
	@$(SAY) if pgrep -x metabox > /dev/null; then \
		step "Stop the running metabox"; \
		pkill -x metabox || true; \
		for attempt in $$(seq 50); do pgrep -x metabox > /dev/null || break; sleep 0.1; done; \
	fi
endef

define wait_metabox
	@$(SAY) for attempt in $$(seq 50); do \
		sleep 0.1; \
		pgrep -x metabox > /dev/null || break; \
		if curl -s $(URL) | grep -q '<title>metabox</title>'; then \
			ok "metabox is running at $(URL)"; \
			info "log: $(BUILD_NAME)/metabox.log"; \
			exit 0; \
		fi; \
	done; \
	fail "metabox did not start, see $(BUILD_NAME)/metabox.log:"; \
	printf '$(C_ERROR)' >&2; sed 's/^/  /' $(METABOX_LOG) >&2; printf '$(C_OFF)' >&2; exit 1
endef

run:
	$(stop_metabox)
	@$(MAKE) --no-print-directory metabox
	@$(SAY) step "Start metabox ($(ENGINE))"
	@nohup $(METABOX) --engine $(ENGINE) > $(METABOX_LOG) 2>&1 &
	$(wait_metabox)

serve:
	$(stop_metabox)
	@$(MAKE) --no-print-directory metabox
	@$(SAY) step "Start the metabox server"
	@nohup $(METABOX) --serve > $(METABOX_LOG) 2>&1 &
	$(wait_metabox)

mql5: prepare
	@$(SAY) run "Generate the MQL5 API" $(GO) run ./cmd/mql5gen
	@$(SAY) run "Generate the MQL5 constants" $(GO) run ./cmd/mql5constants
	@$(MAKE) --no-print-directory format

format:
	@$(SAY) run "Format the MQL5 sources" find . -path ./vendor -prune -o -type f \
		\( -name '*.mqh' -o -name '*.mql' -o -name '*.mq5' \) -exec $(CLANG_FORMAT) -i --style=file {} +

mt5expert: prepare mql5
	@mkdir -p $(BUILD_DIR)
	@$(SAY) run "Build metabox.dll for MetaTrader 5" \
		env CGO_ENABLED=1 GOOS=windows GOARCH=amd64 CC=$(MT5CC) \
		$(GO) build -buildmode=c-shared -ldflags "$(LDFLAGS)" -o $(METABOX_DLL) ./cmd/mt5expert && \
		info "$(BUILD_NAME)/metabox.dll, $$(size $(METABOX_DLL))"

test: prepare
	@$(SAY) run "Test the Go packages" $(GO) test -cover ./...
	@$(MAKE) --no-print-directory -C $(SERIES_DIR) test

NODE := node
SHOTS :=

shots:
	@$(SAY) run "Take the UI screenshots" $(NODE) scripts/uishots.js $(SHOTS)

samples: prepare
	@$(SAY) run "Generate the format samples" $(NODE) scripts/websamples.js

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
	@$(SAY) run "Remove the build files" bash -c "find . -type d -empty -delete && \
		rm -f $(METABOX) $(METABOX_EXE) $(METABOX_DLL) $(BUILD_DIR)/metabox.h $(METABOX_LOG) \
		$(WINDOWS_RESOURCES) $(BUILD_DIR)/metabox.json $(BUILD_DIR)/metabox.exe.json metabox_debug"
	@$(MAKE) --no-print-directory -C $(SERIES_DIR) clean

tidy:
	@$(SAY) run "Tidy go.mod" $(GO) mod tidy

vendor:
	@$(SAY) run "Vendor the modules" $(GO) mod vendor

.PHONY: all prepare metabox metabox.exe electron commit run serve mql5 format mt5expert test shots samples \
	stress profile clean tidy vendor
