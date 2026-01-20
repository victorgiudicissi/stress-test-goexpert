.PHONY: build docker-build clean

BINARY := stress-cli
CMD := ./cmd/cli
BUILD_DIR := bin

build:
	@echo "==> Building $(BINARY)"
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 GOOS=$(shell go env GOOS) GOARCH=$(shell go env GOARCH) \
		go build -ldflags "-s -w" -o $(BUILD_DIR)/$(BINARY) $(CMD)

docker-build:
	@echo "==> Building docker image: $(BINARY):latest"
	docker build -t $(BINARY):latest .
