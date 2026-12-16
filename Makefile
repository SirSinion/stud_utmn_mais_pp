.PHONY: up build generate test

up: build
	docker compose up -d --build

build:
	CGO_ENABLED=0 GOOS=linux go build -o bin/ ./cmd/...

generate:
	protoc --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative api/cosmic.proto

test:
	go test ./...

local = docker compose -f compose.yaml -f compose.local.yaml

.PHONY: local check down
local: build
	$(local) up -d --build

check: local
	CGO_ENABLED=0 GOOS=linux go test -c -tags integration -o bin/check ./tests
	$(local) run --rm --build check

down:
	$(local) down
