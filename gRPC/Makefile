GO ?= go
PROTOC ?= protoc

.DEFAULT_GOAL := help
.PHONY: help generate build run-orders run-kitchen

help:
	@printf '%s\n' \
	  'generate     Regenerate the Go files from orderspb/orders.proto' \
	  'build        Build both services' \
	  'run-orders   Start the gRPC orders service on :9000' \
	  'run-kitchen  Start the HTTP kitchen service on :1000'

generate:
	cd orderspb && $(PROTOC) -I . \
	  --go_out=. --go_opt=paths=source_relative \
	  --go-grpc_out=. --go-grpc_opt=paths=source_relative \
	  orders.proto

build:
	$(GO) build ./...

run-orders:
	$(GO) run ./orders

run-kitchen:
	$(GO) run ./kitchen
