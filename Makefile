GO := go

VERSION := 0.2.0
LOCALVERSION := $(shell git describe --dirty 2> /dev/null || echo $(VERSION))

LDFLAGS :=

metabox: cmd/metabox/metabox.go
	$(GO) build -ldflags "$(LDFLAGS)" $<

test:
	$(GO) test -cover ./...

clean:
	find . -type d -empty -delete
	$(RM) metabox
	$(RM) metabox_debug

tidy:
	$(GO) mod tidy

vendor:
	$(GO) mod vendor

.PHONY: metabox test clean tidy vendor
