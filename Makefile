.PHONY: swagger
swagger:
	@echo "Checking if swag is installed..."
	@which swag > /dev/null || (echo "Error: swag CLI tool is not installed." && \
		echo "Please install it first:" && \
		echo "  go install github.com/swaggo/swag/cmd/swag@latest" && \
		echo "" && \
		echo "Then add GOPATH/bin to your PATH:" && \
		echo "  export PATH=\$$PATH:\$$(go env GOPATH)/bin" && \
		exit 1)
	@echo "Generating Swagger documentation..."
	@swag init -g cmd/server/main.go -o docs
	@echo "Swagger documentation generated successfully!"
	@echo "Access it at: http://localhost:8080/swagger/index.html"

.PHONY: install-swag
install-swag:
	@echo "Installing swag CLI tool..."
	@go install github.com/swaggo/swag/cmd/swag@latest
	@echo "swag installed successfully!"
	@echo "Make sure GOPATH/bin is in your PATH:"
	@echo "  export PATH=\$$PATH:\$$(go env GOPATH)/bin"

.PHONY: run
run:
	@go run cmd/server/main.go

.PHONY: build
build:
	@go build -o bin/mia cmd/server/main.go

.PHONY: test
test:
	@go test ./...
