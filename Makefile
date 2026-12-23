.PHONY: run build test sample

run:
	go run ./cmd/api

build:
	go build -o bin/app-gateway ./cmd/api

test:
	go test ./...

# Requires a running gateway (make run in another terminal).
sample:
	chmod +x samples/leave-request/register.sh
	./samples/leave-request/register.sh
