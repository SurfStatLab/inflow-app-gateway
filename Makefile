.PHONY: run build test sample vue-sample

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

# Requires FLOW_ID and npm in samples/vue-spa.
vue-sample:
	chmod +x samples/vue-spa/pack-and-register.sh
	cd samples/vue-spa && ./pack-and-register.sh
