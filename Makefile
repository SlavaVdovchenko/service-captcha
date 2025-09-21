#.PHONY important!
.PHONY: proto tidy build run clean docker-build docker-run

SHELL := /bin/bash

APP := captcha
PKG := github.com/SlavaVdovchenko/service-captcha

PROTO_DIR := proto
PB_DIR := pkg

GO := go
PROTOC := protoc

all: build

## Генерация protobuf-кода
proto:
	@mkdir -p $(PB_DIR)
	@$(GO) install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	@$(GO) install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	$(PROTOC) -I $(PROTO_DIR) 	  --go_out=$(PB_DIR) --go_opt=paths=source_relative 	  --go-grpc_out=$(PB_DIR) --go-grpc_opt=paths=source_relative 	  $(PROTO_DIR)/balancer/v1/balancer.proto 	  $(PROTO_DIR)/captcha/v1/captcha.proto

tidy:
	$(GO) mod tidy

build: proto
	$(GO) build -o bin/$(APP) ./cmd/$(APP)

run: build
	./bin/$(APP)

docker-build:
	docker build -t $(APP)-svc:latest .

docker-run: docker-build
	docker run --rm -p 8080:8080 -p 39000:39000 		-e HTTP_PORT=8080 -e MIN_PORT=39000 -e MAX_PORT=39000 $(APP)-svc:latest

clean:
	rm -rf bin
