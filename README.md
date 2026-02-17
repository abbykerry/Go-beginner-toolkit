# Go Beginner Toolkit: Hello World API

## Overview

A minimal HTTP server in Go with two endpoints:

* `/` → returns "Hello, Go World!"
* `/hello?name=YourName` → returns a personalized greeting

## Requirements

* Go 1.21+
* Terminal / Command Prompt
* Any code editor (VS Code recommended)

## How to Run

1. Open terminal in project directory
2. Initialize modules:

   ```bash
   go mod tidy
   ```
3. Start server:

   ```bash
   go run main.go
   ```
4. Open browser:

   * [http://localhost:8080](http://localhost:8080)
   * [http://localhost:8080/hello?name=YourName](http://localhost:8080/hello?name=YourName)

## Expected Output

* `/` → `Hello, Go World!`
* `/hello?name=Abby` → `Hello, Abby!`

## Common Issues

* Port in use → change port in `main.go`
* Go not installed → [https://golang.org/dl/](https://golang.org/dl/)
* Server not running → ensure correct directory and run `go mod tidy`

## References

* [Official Go docs](https://go.dev/doc/)
* [net/http docs](https://pkg.go.dev/net/http)
