.PHONY: all generate build vet test run clean

GO ?= go
PROTOC ?= protoc
PROTO_DIR := proto/stream/v1
PROTO_OUT := proto/stream/v1

# Detect protoc plugin paths from Go environment
PROTOC_GEN_GO := $(shell go env GOPATH)/bin/protoc-gen-go
PROTOC_GEN_GO_GRPC := $(shell go env GOPATH)/bin/protoc-gen-go-grpc

all: generate build vet test

generate:
	@mkdir -p $(PROTO_DIR)
	$(PROTOC) --proto_path=$(PROTO_DIR) \
		--plugin=protoc-gen-go=$(PROTOC_GEN_GO) \
		--plugin=protoc-gen-go-grpc=$(PROTOC_GEN_GO_GRPC) \
		--go_out=$(PROTO_OUT) --go_opt=paths=source_relative \
		--go-grpc_out=$(PROTO_OUT) --go-grpc_opt=paths=source_relative \
		$(PROTO_DIR)/stream.proto

build: generate
	$(GO) build ./...

vet: build
	$(GO) vet ./...

test: vet
	$(GO) test -v ./...

run: build
	$(GO) run ./cmd/maltose $(ARGS)

clean:
	rm -f $(PROTO_DIR)/stream.pb.go $(PROTO_DIR)/stream_grpc.pb.go
	$(GO) clean -cache
