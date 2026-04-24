.PHONY: build test run-doctor

build:
	go build -o blackframe ./cmd/blackframe

test:
	go test ./...

run-doctor: build
	./blackframe doctor
