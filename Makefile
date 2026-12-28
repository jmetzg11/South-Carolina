.PHONY: fmt generate run test check

fmt:
	go fmt ./...
	go tool templ fmt ui/views

generate:
	go tool templ generate

run: fmt
	go tool air

test: generate 
	go test ./...

check: fmt generate 
	go vet ./...
	go test ./...
