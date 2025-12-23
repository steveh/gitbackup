all: clean lint test build

.PHONY: build
build:
	CGO_ENABLED=0 go build -o gitbackup -trimpath -mod=readonly -ldflags="-s -w -X main.version=$(shell git describe --always)"

.PHONY: clean
clean:
	@rm -f gitbackup
	@rm -rf dist

.PHONY: install
install: clean build
	sudo install gitbackup /usr/local/bin

.PHONY: lint
lint:
	go vet ./...
	golangci-lint run

.PHONY: fix
fix:
	golangci-lint run --fix

.PHONY: fmt
fmt:
	go fmt ./...

.PHONY: test
test:
	go test ./...

.PHONY: tidy
tidy:
	go mod tidy

.PHONY: dev
dev: clean fmt fix test build
