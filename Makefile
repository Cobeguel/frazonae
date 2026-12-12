FILES = $(shell find . -type f -name '*.go')

build:
	go install ./cmd/frazonae

lint:
	go install ./...
	go vet ./...

gofmt:
	@gofmt -s -w $(FILES)
	@gofmt -r '&α{} -> new(α)' -w $(FILES)
	@goimports -w -local github.com/Cobeguel/frazonae .
