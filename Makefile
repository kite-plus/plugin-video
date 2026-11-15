PLUGIN := plugin.wasm
GO     ?= go

all: $(PLUGIN)

$(PLUGIN): go.mod main_wasm.go transform.go
	GOOS=wasip1 GOARCH=wasm $(GO) build -buildmode=c-shared -trimpath -o $@ .

test:
	$(GO) test ./...

clean:
	rm -f $(PLUGIN)

.PHONY: all test clean
