# Swagger Documentation

This directory contains auto-generated Swagger/OpenAPI documentation.

## Generating Documentation

To generate or update the Swagger documentation:

```bash
# Install swag CLI tool (if not already installed)
go install github.com/swaggo/swag/cmd/swag@latest

# Generate documentation
make swagger

# Or manually:
swag init -g cmd/server/main.go -o docs
```

## Accessing Documentation

Once the server is running, access the Swagger UI at:

- **Swagger UI**: http://localhost:8080/swagger/index.html
- **Swagger JSON**: http://localhost:8080/swagger/doc.json

## Files

- `docs.go` - Auto-generated Go code containing Swagger spec
- `swagger.json` - OpenAPI 3.0 JSON specification
- `swagger.yaml` - OpenAPI 3.0 YAML specification

**Note**: These files are auto-generated. Do not edit them manually. Edit the annotations in the source code instead.
