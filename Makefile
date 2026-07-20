.PHONY: build test lint run clean tidy

BINARY=three-body
CMD=./cmd/three-body

build:
	go build -o bin/$(BINARY) $(CMD)

run: build
	./bin/$(BINARY)

test:
	go test ./... -race -count=1

test-cover:
	go test ./... -race -count=1 -coverprofile=coverage.txt -covermode=atomic

lint:
	@which golangci-lint > /dev/null || (echo "golangci-lint not installed" && exit 1)
	golangci-lint run

tidy:
	go mod tidy

clean:
	rm -rf bin/ dist/ coverage.txt

bazi-cli:
	go build -o bin/bazi-cli ./cmd/bazi-cli
