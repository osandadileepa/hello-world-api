# Hello World API

Simple Go HTTP API that responds based on the first letter of the `name` query parameter.

## Rules
- First letter A–M (case-insensitive) → 200 `{ "message": "Hello <name>" }`
- First letter N–Z, missing name, empty name, or non-alphabetic first letter → 400 `{ "error": "Invalid Input" }`

## Deliverables

- Used only standard library (net/http) as requested
- Handler is in separate package for testability and clean architecture
- First letter comparison is case-insensitive and uses runes (safe for Unicode)
- Non-alphabetic first characters are treated as invalid (consistent with the spirit of the rule)
- All responses are proper JSON with correct Content-Type header
- Comprehensive tests covering valid, invalid, and edge cases

## Project Structure

hello-world-api/
│── handler/
│   ├── hello_handler.go
│   └── hello_handler_test.go
│── main.go
└── README.md

## How to run App

```bash
cd /path/to/your/project
go run main.go
```

## Instructions to Test with CURL

curl "http://localhost:8080/hello-world?name=Alice"
#### → {"message":"Hello Alice"}

curl "http://localhost:8080/hello-world?name=Zoe"
#### → {"error":"Invalid Input"}


## How to run Tests

```bash
go test ./... -v
```
