.PHONY: default test lint vet fix fix-do tidy

default: lint test

lint: vet fix

test:
	go test -cover -race ./...

vet:
	go vet ./...

fix:
	go fix -diff ./...

fix-do:
	go fix ./...

tidy:
	go mod tidy -v
