.PHONY: dev build-assets build test

build-assets:
	npm --prefix public run build

build: build-assets
	go build -tags fs_embed -o pastein ./cmd

dev:
	go run ./cmd

test:
	go test ./...
	go test -tags fs_embed ./...
