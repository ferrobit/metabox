GO := go

VERSION := 0.2.0
LOCALVERSION := $(shell git describe --dirty 2> /dev/null || echo $(VERSION))

LDFLAGS :=

metabox: cmd/metabox/metabox.go
	$(GO) build -ldflags "$(LDFLAGS)" $<

clean:
	find . -type d -empty -delete
	$(RM) metabox
	$(RM) metabox_debug

tidy:
	$(GO) mod tidy

vendor:
	$(GO) mod vendor

.PHONY: metabox clean tidy vendor
