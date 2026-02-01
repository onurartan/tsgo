.PHONY: run run-chat test

all: run

run: 
	@go run main.go run ./examples/index.tsgo
	
run-chat: 
	@go run main.go run ./examples/chat.tsgo

test:
	@go test ./...
