.PHONY: fmt generate run

fmt:
	go fmt ./...
	go tool templ fmt ui/views

generate:
	go tool templ generate

run: fmt
	go tool air
