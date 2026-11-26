GO := go

VERSION := 0.2.0
LOCALVERSION := $(shell git describe --dirty 2> /dev/null || echo $(VERSION))

LDFLAGS :=

MT5CC := x86_64-w64-mingw32-gcc
CLANG_FORMAT := clang-format

PORT := 8800
URL := http://localhost:$(PORT)/

metabox: cmd/metabox/metabox.go
	$(GO) build -ldflags "$(LDFLAGS)" $<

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
	nohup ./metabox > metabox.log 2>&1 &
	$(wait_metabox)

serve:
	$(stop_metabox)
	$(MAKE) --no-print-directory metabox
	nohup ./metabox --serve > metabox.log 2>&1 &
	$(wait_metabox)

DESKTOP_DIR := $(HOME)/.local/share/applications
ICON_DIR := $(HOME)/.local/share/icons/hicolor

desktop: metabox
	install -d $(DESKTOP_DIR) $(ICON_DIR)/scalable/apps
	install -m 644 assets/icons/metabox.svg $(ICON_DIR)/scalable/apps/metabox.svg
	for size in 16 32 48 64 128 256 512; do \
		install -d $(ICON_DIR)/$${size}x$${size}/apps; \
		install -m 644 assets/icons/metabox-$$size.png $(ICON_DIR)/$${size}x$${size}/apps/metabox.png; \
	done
	printf '%s\n' '[Desktop Entry]' 'Type=Application' 'Name=metabox' \
		'Comment=Quotes database viewer' 'Exec=$(CURDIR)/metabox' 'Path=$(CURDIR)' \
		'Icon=metabox' 'Terminal=false' 'Categories=Office;Finance;' 'StartupWMClass=metabox' \
		> $(DESKTOP_DIR)/metabox.desktop
	update-desktop-database $(DESKTOP_DIR) 2> /dev/null || true
	gtk-update-icon-cache -q $(ICON_DIR) 2> /dev/null || true

mql5:
	$(GO) run ./cmd/mql5gen
	$(MAKE) --no-print-directory format

format:
	find . -path ./vendor -prune -o -type f \( -name '*.mqh' -o -name '*.mql' -o -name '*.mq5' \) \
		-print0 | xargs -0 -r $(CLANG_FORMAT) -i --style=file

mt5expert:
	CGO_ENABLED=1 GOOS=windows GOARCH=amd64 CC=$(MT5CC) \
		$(GO) build -buildmode=c-shared -ldflags "$(LDFLAGS)" -o metabox.dll ./cmd/mt5expert

test:
	$(GO) test -cover ./...

STRESS_DURATION := 24h
STRESS_DIR := /dev/shm

stress:
	$(GO) test -race -v -timeout 0 -run TestStress ./pkg/database/sequence \
		-args -stress.duration=$(STRESS_DURATION) -stress.dir=$(STRESS_DIR)

clean:
	find . -type d -empty -delete
	$(RM) metabox
	$(RM) metabox_debug
	$(RM) metabox.log
	$(RM) metabox.dll metabox.h

tidy:
	$(GO) mod tidy

vendor:
	$(GO) mod vendor

.PHONY: metabox run serve desktop mql5 format mt5expert test stress clean tidy vendor
