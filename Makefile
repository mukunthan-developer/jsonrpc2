.PHONY: fmt test race vet check example

fmt:
	gofmt -w $$(find . -name '*.go' -type f)

test:
	go test ./...

race:
	go test -race ./...

vet:
	go vet ./...

check: fmt test race vet

example:
	go run ./cmd/server
