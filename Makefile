PLUGIN := plugin.wasm
GO     ?= go

# What a package carries, which is the same list `kite plugin pack` puts in
# the zip the app center collects. A tarball of it is for whoever would
# rather have one; both are reproducible, so the same files give the same
# bytes and a checksum keeps meaning something.
PACKED  := plugin.yaml plugin.wasm LICENSE README.md README.zh-CN.md
IDENT   ?= $(shell sed -n 's/^id: *//p' plugin.yaml)
VERSION ?= $(shell sed -n 's/^version: *//p' plugin.yaml)
DIST    := dist
TARBALL := $(DIST)/$(IDENT)-$(VERSION).tar.gz

all: $(PLUGIN)

$(PLUGIN): go.mod main_wasm.go transform.go
	GOOS=wasip1 GOARCH=wasm $(GO) build -buildmode=c-shared -trimpath -o $@ .

test:
	$(GO) test ./...

tar: $(TARBALL)

$(TARBALL): $(PACKED)
	@mkdir -p $(DIST)/stage
	@find $(DIST)/stage -mindepth 1 -delete
	@mkdir -p $(DIST)/stage/$(IDENT)
	@cp $(PACKED) $(DIST)/stage/$(IDENT)/
	@for dir in assets i18n; do \
		if [ -d "$$dir" ]; then cp -R "$$dir" $(DIST)/stage/$(IDENT)/; fi; \
	done
	@tar --sort=name --owner=0 --group=0 --numeric-owner \
		--mtime='2000-01-01 00:00:00Z' -czf $@ -C $(DIST)/stage $(IDENT)
	@echo "packed $(IDENT) $(VERSION) in $@"
	@sha256sum $@

clean:
	rm -f $(PLUGIN)

.PHONY: all test tar clean
