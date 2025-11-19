build:
	@cd cmd
	@go mod tidy
	@go build -o bin/file_categorizer cmd/main.go 
