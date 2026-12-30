FILES = $(shell find . -type f -name '*.go')

infra-up:
	docker compose -f docker-compose.infra.yml up -d

infra-down:
	docker compose -f docker-compose.infra.yml down

build:
	go install ./cmd/frazonae

lint:
	go build ./...
	go vet ./...

gofmt:
	@gofmt -s -w $(FILES)
	@gofmt -r '&α{} -> new(α)' -w $(FILES)
	@goimports -w -local github.com/Cobeguel/frazonae .
