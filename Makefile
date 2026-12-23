.PHONY: run build test sample sample-vue-flow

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

# Vue guest + FloMorphic kind=flow (needs FLOMORPHIC_URL + JWT in .env).
sample-vue-flow:
	chmod +x samples/vue-dq-completeness/register.sh
	./samples/vue-dq-completeness/register.sh
