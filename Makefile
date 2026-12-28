.PHONY: fmt generate run test check

ENV := set -a; . ./.env; set +a;
	
fmt:
	go fmt ./...
	go tool templ fmt ui/views

generate:
	go tool templ generate

run: fmt
	$(ENV) go tool air

test: generate 
	go test ./...

check: fmt generate 
	go vet ./...
	go test ./...
