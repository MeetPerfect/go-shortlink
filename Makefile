.PHONY: run test vet build docker fmt

run:
	go run ./cmd/server

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w .

build:
	go build -o bin/server ./cmd/server

docker:
	docker build -t go-shortlink:latest .
