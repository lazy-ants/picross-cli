BIN := bin/picross

.PHONY: build test vet fmt run clean check

build:
	go build -o $(BIN) ./cmd/picross

test:
	go test -race ./...

vet:
	go vet ./...

fmt:
	gofmt -w .

# check is what CI runs: formatting, vet and tests.
check:
	@test -z "$$(gofmt -l .)" || { echo "gofmt needed:"; gofmt -l .; exit 1; }
	$(MAKE) vet test

run:
	go run ./cmd/picross

clean:
	go clean
	@rm -f $(BIN)
