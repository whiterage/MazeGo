BINARY      = maze
WEB         = web
BUILD_DIR   = ./build
INSTALL_DIR = $(HOME)/.local/bin

.PHONY: all build build-web run run-web install uninstall test test-coverage fmt vet clean dist

all: build

build:
	go build -o $(BUILD_DIR)/$(BINARY) ./cmd/$(BINARY)

build-web:
	go build -o $(BUILD_DIR)/$(WEB) ./cmd/$(WEB)

run: build
	$(BUILD_DIR)/$(BINARY)

run-web: build-web
	$(BUILD_DIR)/$(WEB)

install: build
	mkdir -p $(INSTALL_DIR)
	cp $(BUILD_DIR)/$(BINARY) $(INSTALL_DIR)/$(BINARY)

uninstall:
	rm -f $(INSTALL_DIR)/$(BINARY)

test:
	go test -v -timeout 120s ./...

test-coverage:
	go test -cover ./...

fmt:
	go fmt ./...

vet:
	go vet ./...

clean:
	rm -rf $(BUILD_DIR)
	rm -f maze_dist.tar.gz
	go clean -testcache

dist: clean
	tar --exclude='./.git' --exclude='maze_dist.tar.gz' -czf maze_dist.tar.gz .
