
.PHONY: build test clean run-daemon fmt vet

BINARY_DIR := bin

build:
	mkdir -p $(BINARY_DIR)
	go build -o $(BINARY_DIR)/flux ./cmd/flux
	go build -o $(BINARY_DIR)/fluxd ./cmd/fluxd

test:
	go test ./...

fmt:
	gofmt -w cmd internal pkg adapters

vet:
	go vet ./...

run-daemon: build
	./$(BINARY_DIR)/fluxd

clean:
	rm -rf $(BINARY_DIR)
