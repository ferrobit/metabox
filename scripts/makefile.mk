SHELL := /bin/bash

GO := go

VERSION := 0.2.0
LOCALVERSION := $(shell git describe --dirty 2> /dev/null || echo $(VERSION))

LDFLAGS :=

# NOTE: go-series builds its codec misa77 (C++) through cgo, so Windows builds name a C++ compiler.
MT5CC := x86_64-w64-mingw32-gcc
MT5CXX := x86_64-w64-mingw32-g++
WINCC := x86_64-w64-mingw32-gcc
WINCXX := x86_64-w64-mingw32-g++
WINDRES := x86_64-w64-mingw32-windres
CLANG_FORMAT := clang-format
GOLANGCI_LINT := golangci-lint
UPX := upx
UPX_FLAGS := --best --lzma
UPX_JOBS := $(shell nproc 2> /dev/null || echo 1)
LZBENCH_COMMIT := 3806320b47a491b144547a07ce968c1ebd7b0aed
LZBENCH_FLAGS := BUILD_ONLY="LZ4 LIZARD ZSTD UCL LIBDEFLATE BROTLI GOBRRR XZ LZMA FASTLZMA2 LZHAM \
	KANZI LZAV ZXC MISA77 LZFSE SNAPPY OPENZL BZIP3 PPMD"
WINE := wine
METAEDITOR := $(HOME)/.wine/drive_c/Program Files/MetaTrader 5/MetaEditor64.exe
XVFB := auto

BUILD_NAME := ../metabox-build
BUILD_DIR := $(abspath $(BUILD_NAME))
WINDOWS_RESOURCES := $(BUILD_DIR)/windows/metabox.syso
METABOX := $(BUILD_DIR)/metabox
METABOX_EXE := $(BUILD_DIR)/metabox.exe
METABOX_DLL := $(BUILD_DIR)/metabox.dll
METABOX_OUT := $(BUILD_DIR)/metabox.out
MT5RUN := $(BUILD_DIR)/mt5run
MT5RUN_EXE := $(BUILD_DIR)/mt5run.exe
MT5RUN_FLAGS :=
DIST_DIR := $(BUILD_DIR)/dist
LZBENCH_DIR := $(BUILD_DIR)/lzbench
LZBENCH := $(LZBENCH_DIR)/lzbench
PUSH_PENDING := $(BUILD_DIR)/push.pending
MQL5_DIR := pkg/ports/mql5
MQL5_BUILD := $(BUILD_DIR)/mql5
MQL5_DEPENDS := scripts/mql.depends
MQL5_STAMP := $(MQL5_BUILD)/mql.md5
MQL5_DLL := $(MQL5_DIR)/experts/metabox/metabox_udp.dll
MQL5_DLL_SOURCE := $(MQL5_DIR)/dll/udp.c

PORT := 8800
URL := http://localhost:$(PORT)/

ENGINE := electron

COMMIT_FILE := scripts/commit.txt
COMMIT_RUN := scripts/commit.run
REPO_LIST := $(CURDIR)/scripts/repo.list
LIBRARIES := $(notdir $(wildcard lib/*))

# NOTE: `make V=1` also prints every command. Colors are on when the output is a terminal;
# `make COLOR=0` or the variable NO_COLOR turns them off. The functions of the recipes (`run`,
# `stream`, `start`, `stop`, `ok`, `info`, `fail`) live in scripts/makefile.sh.
V := 0
TERMINAL := $(shell if [ -t 2 ] && [ "$$TERM" != dumb ]; then echo 1; fi)
COLOR := $(if $(NO_COLOR),,$(TERMINAL))
LIVE := $(if $(filter 1,$(V)),,$(TERMINAL))
SAY := MAKE_VERBOSE=$(V) MAKE_COLOR=$(COLOR) MAKE_LIVE=$(LIVE) MAKE_BUILD_NAME=$(BUILD_NAME) \
	MAKE_REPO_LIST=$(REPO_LIST) && source scripts/makefile.sh &&

# NOTE: `prune` runs from the recipe, so it is the last step even with `make -j`.
all: prepare defaults mql5 mql5dll samples metabox metabox.exe mt5expert mt5run ex5 textwidth commit
	@$(MAKE) --no-print-directory prune
	@$(SAY) ok "Everything is built in $(BUILD_NAME)"

prepare:
	@$(SAY) if [ -f $(COMMIT_RUN) ]; then \
		run "Run $(COMMIT_RUN)" bash -e $(COMMIT_RUN) && rm -f $(COMMIT_RUN); \
	fi

# NOTE: Linux metabox runs the Electron installed in the system; Windows metabox uses WebView2.
metabox: prepare defaults mql5 mql5dll samples
	@mkdir -p $(BUILD_DIR)
	@$(SAY) run --file $(METABOX) "Build metabox for Linux" \
		$(GO) build -ldflags "$(LDFLAGS)" -o $(METABOX) ./cmd/metabox

# NOTE: Go takes a .syso file only from the package folder, so the external linker adds the
# resources instead.
metabox.exe: prepare defaults mql5 mql5dll samples
	@mkdir -p $(dir $(WINDOWS_RESOURCES))
	@$(SAY) run "Compile Windows resources" \
		$(WINDRES) -I pkg/ports/windows -O coff -o $(WINDOWS_RESOURCES) pkg/ports/windows/metabox.rc
	@$(SAY) run --file $(METABOX_EXE) "Build metabox.exe for Windows" \
		env CGO_ENABLED=1 GOOS=windows GOARCH=amd64 CC=$(WINCC) CXX=$(WINCXX) \
		$(GO) build \
		-ldflags "$(LDFLAGS) -H windowsgui -linkmode external -extldflags $(WINDOWS_RESOURCES)" \
		-o $(METABOX_EXE) ./cmd/metabox

# NOTE: A push follows only a new commit; a failed push stays pending for the next `make commit`.
commit: metabox metabox.exe mt5expert mt5run ex5 textwidth
	@mkdir -p $(BUILD_DIR)
	@$(SAY) for library in $(LIBRARIES); do \
		file=scripts/commit.$$library.txt; \
		if [ ! -f $$file ]; then \
			continue; \
		elif [ ! -e lib/$$library/.git ]; then \
			fail "lib/$$library is not a git repository, $$file is kept"; \
		else \
			run "Commit lib/$$library: $$(head -n 1 $$file)" bash -c "git -C lib/$$library add -A && \
				git -C lib/$$library commit -q -F $(CURDIR)/$$file" && rm -f $$file && \
				touch $(PUSH_PENDING) || exit 1; \
		fi; \
	done
	@$(SAY) if [ -f $(COMMIT_FILE) ]; then \
		run "Commit: $$(head -n 1 $(COMMIT_FILE))" bash -c "git add -A && \
			git commit -q -F $(COMMIT_FILE)" && rm -f $(COMMIT_FILE) && touch $(PUSH_PENDING); \
	else \
		skip "Commit $(COMMIT_FILE)" "nothing to commit" $$SECONDS; \
	fi
	@if [ -f $(PUSH_PENDING) ]; then \
		$(MAKE) --no-print-directory push && rm -f $(PUSH_PENDING); \
	fi

# NOTE: Removes the worktrees of .claude/worktrees older than two hours and the claude/* branches
# merged into HEAD; git keeps what has changes or is not merged (`prune` in scripts/makefile.sh).
prune:
	@$(SAY) run "Remove old worktrees and merged branches" prune

push:
	@$(SAY) for library in $(LIBRARIES); do \
		if [ -e lib/$$library/.git ]; then \
			push lib/$$library || exit 1; \
		fi; \
	done
	@$(SAY) push .

run:
	@$(SAY) stop
	@$(MAKE) --no-print-directory metabox
	@$(SAY) start "Start metabox ($(ENGINE))" $(URL) $(METABOX_OUT) $(METABOX) --engine $(ENGINE)

# NOTE: `make up` stops the running metabox, runs `make` (build, commit, push) and starts metabox
# again like `make run`; when a step of `make` fails, metabox stays stopped.
up:
	@$(SAY) stop
	@$(MAKE) --no-print-directory all
	@$(SAY) start "Start metabox ($(ENGINE))" $(URL) $(METABOX_OUT) $(METABOX) --engine $(ENGINE)

serve:
	@$(SAY) stop
	@$(MAKE) --no-print-directory metabox
	@$(SAY) start "Start the metabox server" $(URL) $(METABOX_OUT) $(METABOX) --serve

mql5: prepare
	@$(SAY) run "Generate the MQL5 API" $(GO) run ./cmd/mql5gen -clang-format $(CLANG_FORMAT)
	@$(SAY) run "Generate the MQL5 constants" $(GO) run ./cmd/mql5consts -clang-format $(CLANG_FORMAT)
	@$(MAKE) --no-print-directory format

format:
	@$(SAY) run "Format the MQL5 sources" find . -path ./vendor -prune -o -type f \
		\( -name '*.mqh' -o -name '*.mql' -o -name '*.mq5' \) -exec $(CLANG_FORMAT) -i --style=file {} +

# NOTE: MetaEditor is optional. It compiles a copy of the MQL5 sources in the build folder, so the
# EX5 files and the logs stay out of the project. It is not run when every EX5 is there and the
# fingerprint of the files of $(MQL5_DEPENDS) and of MetaEditor is the one of the last build.
# Without a screen MetaEditor runs in the background on the virtual screen of Xvfb (XVFB=auto;
# `XVFB=yes` always, `XVFB=no` never).
ex5: prepare mql5 mql5dll
	@$(SAY) stamp=$$(fingerprint $(MQL5_DEPENDS) "$(METAEDITOR)"); \
	if [ "$$(cat $(MQL5_STAMP) 2> /dev/null)" = "$$stamp" ] && \
		mql5compiled $(MQL5_DIR) $(MQL5_BUILD); then \
		skip "Compile the MQL5 programs" "up to date"; \
	elif ! command -v $(WINE) > /dev/null; then \
		info "No $(WINE), the MQL5 programs are not compiled"; \
	elif [ ! -f "$(METAEDITOR)" ]; then \
		info "No MetaEditor, the MQL5 programs are not compiled"; \
	elif XVFB=$(XVFB) xvfbneeded && ! command -v Xvfb > /dev/null; then \
		info "No screen and no Xvfb (xorg-server-xvfb), the MQL5 programs are not compiled"; \
	else \
		XVFB=$(XVFB) && run "Start the virtual screen (Xvfb)" xvfbstart && trap xvfbstop EXIT && \
		rm -rf $(MQL5_BUILD) && mkdir -p $(MQL5_BUILD) && cp -r $(MQL5_DIR)/. $(MQL5_BUILD) && \
		for source in $$(find $(MQL5_BUILD) -name '*.mq5' | sort); do \
			run "Compile $${source#$(MQL5_BUILD)/}" \
				mql5compile $(WINE) "$(METAEDITOR)" $(MQL5_BUILD) $$source $(MQL5_DIR) || exit 1; \
		done && echo "$$stamp" > $(MQL5_STAMP); \
	fi

# NOTE: metabox_udp.dll is the UDP link of the connector expert: a thread of it answers the pings of
# metabox at once. metabox carries it inside and installs it next to the connector, so it lies in
# the source tree like the generated MQL5 files. Without a timestamp the same compiler builds the
# same bytes.
mql5dll: prepare
	@$(SAY) run "Build metabox_udp.dll for MetaTrader 5" \
		$(MT5CC) -std=c11 -O2 -s -shared -Wall -Wextra -Werror -o $(MQL5_DLL) $(MQL5_DLL_SOURCE) \
		-lws2_32 -Wl,--no-insert-timestamp

# NOTE: Checks metabox_udp.dll under Wine: the expert of the stand loads it as the connector does,
# the stand pings it and prints the round trips (scripts/stands/udpcheck).
udpcheck: mql5dll
	@$(SAY) stream "Check metabox_udp.dll under Wine" \
		$(GO) run ./scripts/stands/udpcheck -cc $(MT5CC) -wine $(WINE)

# NOTE: Ratio, write and read speed of the database filters (scripts/stands/dbfilter): synthetic
# ticks, or the files in DBFILTER (any import format, e.g. MetaTrader 5 tkc and hcc files).
dbfilter:
	@$(SAY) stream "Measure the database filters" $(GO) run ./scripts/stands/dbfilter $(DBFILTER)

# NOTE: Memory of an import and of parallel reads (scripts/stands/importmem): synthetic ticks,
# options in IMPORTMEM.
importmem:
	@$(SAY) stream "Measure the memory of an import" $(GO) run ./scripts/stands/importmem $(IMPORTMEM)

# NOTE: lzbench (github.com/inikep/lzbench) measures the C codecs for scripts/stands/codecs: its
# sources of LZBENCH_COMMIT are fetched into ../metabox-build/lzbench and built there once.
lzbench:
	@$(SAY) run --file $(LZBENCH) "Build lzbench" \
		buildlzbench $(LZBENCH_DIR) $(LZBENCH_COMMIT) $(LZBENCH_FLAGS)

# NOTE: Ratio, compression and decompression speed of the Go codecs and of the C codecs of
# lzbench on database pages with every filter, sorted by decompression speed
# (scripts/stands/codecs): synthetic ticks, or the files in CODECBENCH.
codecs: lzbench
	@$(SAY) stream "Measure the codecs" \
		$(GO) run ./scripts/stands/codecs -lzbench $(LZBENCH) $(CODECBENCH)

# NOTE: Short waves taken out of ticks by a Fourier transform of a window of 24 hours and by
# filters of the past only (scripts/stands/filters): the error at the right edge, the lag, a
# report with charts in ../metabox-build/filters. FILTERS holds the options and the tick file:
# the newest EURUSD file of ../metabox-build/inspect by default, synthetic ticks without one.
FILTERS ?= $(lastword $(sort $(wildcard $(BUILD_DIR)/inspect/EURUSD/*.tkc)))
filters:
	@$(SAY) stream "Measure the filters of short waves" \
		$(GO) run ./scripts/stands/filters -work $(BUILD_DIR)/filters $(FILTERS)

mt5expert: prepare mql5
	@mkdir -p $(BUILD_DIR)
	@$(SAY) run --file $(METABOX_DLL) "Build metabox.dll for MetaTrader 5" \
		env CGO_ENABLED=1 GOOS=windows GOARCH=amd64 CC=$(MT5CC) CXX=$(MT5CXX) \
		$(GO) build -buildmode=c-shared -ldflags "$(LDFLAGS)" -o $(METABOX_DLL) ./cmd/mt5expert

# NOTE: mt5run finds MetaTrader 5 (Wine prefixes on Linux, Program Files on Windows), installs the
# MQL5 programs into its data folder, compiles them with MetaEditor and starts the terminal.
mt5run: prepare
	@mkdir -p $(BUILD_DIR)
	@$(SAY) run --file $(MT5RUN) "Build mt5run for Linux" \
		$(GO) build -ldflags "$(LDFLAGS)" -o $(MT5RUN) ./cmd/mt5run
	@$(SAY) run --file $(MT5RUN_EXE) "Build mt5run.exe for Windows" \
		env CGO_ENABLED=0 GOOS=windows GOARCH=amd64 \
		$(GO) build -ldflags "$(LDFLAGS)" -o $(MT5RUN_EXE) ./cmd/mt5run

# NOTE: Starts MetaTrader 5 with the expert metabox\remote and answers it over UDP until Ctrl+C;
# `make mt5 MT5RUN_FLAGS='-terminal <folder>'` picks a terminal, `mt5run -h` tells the flags.
# Without a screen MetaEditor compiles in the background on the virtual screen of Xvfb (XVFB); the
# terminal shows on the screen of the session.
mt5: mt5run mql5
	@$(SAY) stream "Start MetaTrader 5 with the UDP expert" \
		$(MT5RUN) -wine $(WINE) -xvfb "$$(XVFB=$(XVFB) xvfbneeded && echo xvfb-run)" \
		$(MT5RUN_FLAGS) start

# NOTE: The Linux and Windows binaries go to $(DIST_DIR) packed by UPX, each packed file is tested.
# UPX packs a file in one thread, so the files are packed at once, $(UPX_JOBS) at a time. UPX does
# not know EX5, so the MQL5 programs are copied as they are. LZMA packs 22 MB in about 10 seconds
# and tighter than NRV, the default method, which takes minutes with `--best`. Some antivirus
# programs on Windows flag files packed by UPX.
dist: metabox metabox.exe mt5expert ex5
	@$(SAY) if ! command -v $(UPX) > /dev/null; then \
		fail "No $(UPX), install the package upx (upx-ucl on Debian and Ubuntu)"; \
		exit 1; \
	fi; \
	rm -rf $(DIST_DIR) && mkdir -p $(DIST_DIR) && \
	upxparallel $(UPX_JOBS) $(UPX) "$(UPX_FLAGS)" $(DIST_DIR) \
		$(METABOX) $(METABOX_EXE) $(METABOX_DLL) && \
	if mql5compiled $(MQL5_DIR) $(MQL5_BUILD); then \
		run "Copy the MQL5 programs to $(BUILD_NAME)/dist/mql5" \
			ex5copy $(MQL5_BUILD) $(DIST_DIR)/mql5; \
	else \
		info "No EX5 files in $(BUILD_NAME)/mql5, the MQL5 programs are not in the dist"; \
	fi

test: prepare defaults
	@$(SAY) stream "Test the Go packages" $(GO) test -cover ./...
	@$(MAKE) --no-print-directory -C $(SERIES_DIR) test

NODE := node
SHOTS :=

shots: defaults
	@$(SAY) stream "Take the UI screenshots" $(NODE) scripts/stands/uishots.js $(SHOTS)

DESKCHECK :=

deskcheck: metabox
	@$(SAY) stream "Check the robots on the real server" \
		$(NODE) scripts/stands/deskcheck.js --binary $(METABOX) \
		$(DESKCHECK)

samples: prepare
	@$(SAY) run "Generate the format samples" $(NODE) scripts/websamples.js

# NOTE: The web reads the built-in values from defaults.js, written from pkg/defaults/defaults.json.
defaults: prepare
	@$(SAY) run "Generate pkg/gui/web/defaults.js" $(GO) run ./cmd/defaultsgen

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
		rm -f $(METABOX) $(METABOX_EXE) $(METABOX_DLL) $(BUILD_DIR)/metabox.h $(METABOX_OUT) \
		$(MT5RUN) $(MT5RUN_EXE) $(WINDOWS_RESOURCES) metabox_debug && rm -rf $(MQL5_BUILD) $(DIST_DIR)"
	@$(MAKE) --no-print-directory -C $(SERIES_DIR) clean

# NOTE: The issues are remarks: they go to the standard error and mark the step yellow; only a
# failure of golangci-lint itself makes it red. All issues are shown, none is cut by the limits.
# golangci-lint must be built with a Go not older than the one of go.mod.
lint:
	@$(SAY) if ! command -v $(GOLANGCI_LINT) > /dev/null; then \
		fail "No $(GOLANGCI_LINT), install it with:"; \
		info "make prerequisites PREREQUISITES=lint"; \
		exit 1; \
	fi; \
	run "Check .golangci.yml" $(GOLANGCI_LINT) config verify && \
	stream "Lint the Go packages" $(GOLANGCI_LINT) run --issues-exit-code=0 --output.text.path=stderr \
		--output.text.colors=false --max-issues-per-linter=0 --max-same-issues=0 ./...

# NOTE: No line of a Markdown file of the project or of a library of lib/ may be longer than 100
# characters; a longer one fails the step and so stops the commit.
textwidth:
	@$(SAY) run "Check the width of the text files" textwidth 100 . $(addprefix lib/,$(LIBRARIES))

# NOTE: Installs the missing packages of docs/prerequisites.txt and updates the others (Manjaro,
# Arch); `make prerequisites PREREQUISITES="build lint"` takes only the named groups.
PREREQUISITES :=

prerequisites:
	@XVFB=$(XVFB) bash scripts/prerequisites.sh $(PREREQUISITES)

# NOTE: Sets up pacman of Manjaro or Arch: 8 parallel downloads and colors in /etc/pacman.conf;
# on Manjaro also the MIRRORS fastest mirrors and their package databases.
MIRRORS := 5

sysconfig:
	@$(SAY) run "Set ParallelDownloads = 8 in /etc/pacman.conf" pacmanoption ParallelDownloads 8 && \
		run "Set Color in /etc/pacman.conf" pacmanoption Color && \
		fastmirrors $(MIRRORS)

tidy:
	@$(SAY) run "Tidy go.mod" $(GO) mod tidy

vendor:
	@$(SAY) run "Vendor the modules" $(GO) mod vendor

.PHONY: all prepare metabox metabox.exe commit push run serve mql5 format ex5 mt5expert mt5run mt5 \
	mql5dll prune dist lint up \
	test shots deskcheck udpcheck dbfilter importmem lzbench codecs filters samples defaults \
	textwidth \
	stress profile clean prerequisites sysconfig tidy vendor
