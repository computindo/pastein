.PHONY: dev build-assets build test

build-assets:
	npm --prefix public run build

build: build-assets
	go build -tags fs_embed -o pastein ./cmd/pastein

dev:
	go run ./cmd/pastein

test:
	go test ./...
	go test -tags fs_embed ./...
