run:
	@go run .

test:
	@go test -v ./...

build:
	@go build .

clean:
	@rm -f ripgrep

.PHONY: run test build clean