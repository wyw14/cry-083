.PHONY: fmt test race vet web-install web-test web-build build run compose-up compose-down

fmt:
	test -z "$$(gofmt -l $$(find . -name '*.go' -not -path './web/node_modules/*'))"

test:
	go test ./...

race:
	go test -race ./...

vet:
	go vet ./...

web-install:
	cd web && npm install

web-test:
	cd web && npm test

web-build:
	cd web && npm run build

build:
	go build -o bin/signalguard ./cmd/server

run:
	go run ./cmd/server

compose-up:
	docker compose up --build

compose-down:
	docker compose down
