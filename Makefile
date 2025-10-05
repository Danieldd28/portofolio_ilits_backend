include .env

.PHONY: run test fmt tidy seed

run:
	go run ./cmd/api

test:
	go test ./...

fmt:
	gofmt -w $$(find . -name '*.go' -not -path './vendor/*')

tidy:
	go mod tidy

seed:
	go run ./cmd/seed
