APP_NAME := mygrep
BIN_DIR  := bin
CMD_DIR  := ./cmd/mygrep

GO      := go
GOFMT   := gofmt
GOLINT  := golint

.PHONY: all fmt vet lint test build clean run-worker1 run-worker2 run-worker3 run-demo

all: fmt vet lint test build

fmt:
	$(GOFMT) -w ./cmd ./internal

vet:
	$(GO) vet ./...

lint:
	$(GOLINT) ./...

test: build
	$(GO) test ./...
	./test/test.sh

build:
	mkdir -p $(BIN_DIR)
	$(GO) build -o $(BIN_DIR)/$(APP_NAME) $(CMD_DIR)

run-worker1: build
	./$(BIN_DIR)/$(APP_NAME) --serve --addr :9001

run-worker2: build
	./$(BIN_DIR)/$(APP_NAME) --serve --addr :9002

run-worker3: build
	./$(BIN_DIR)/$(APP_NAME) --serve --addr :9003

run-demo: build
	./$(BIN_DIR)/$(APP_NAME) --peers localhost:9001,localhost:9002,localhost:9003 -i -n "error" ./test/testdata.txt

clean:
	rm -rf $(BIN_DIR)