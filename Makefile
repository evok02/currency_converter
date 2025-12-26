.DEFAULT_GOAL := run

.PHONY: fmt vet run build

fmt: 
	@go fmt ./...

vet: fmt
	@go vet ./...

build: vet
	@go build -o ./bin/cli/ .

run: build
	@go run .


