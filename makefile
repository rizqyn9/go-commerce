.PHONY: generate build run test tidy

generate: 
	go tool oapi-codegen -config api/oapi-types.yaml api/openapi.yaml
	go tool oapi-codegen -config api/oapi-spec.yaml api/openapi.yaml
	go tool oapi-codegen -config api/oapi-server.yaml api/openapi.yaml
	@echo "Code generated!"

build:
	go build -o bin/server cmd/server/main.go

run:
	go run cmd/server/main.go

test:
	go test ./...

tidy:
	go mod tidy