run:
	go run main.go -prefix="thisguymartin" -region=us-west-1

build:
	go build -o bin/cfn-cleanup .

test:
	go test ./...

test-verbose:
	go test -v ./...

lint:
	go vet ./...

.PHONY: run build test test-verbose lint
