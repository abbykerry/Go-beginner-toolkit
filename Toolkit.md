# Go Beginner Toolkit: Hello World API

## Project Title & Objective

**Title:** Prompt-Powered Kickstart: Building a Beginner’s Toolkit with Go (Golang)

**Objective:** Learn Go by building a minimal HTTP server. This project helps beginners understand how to create a basic API, run it locally, and interact with endpoints.

**Why Go:** Go is simple, fast, and widely used for backend and API development. It's beginner-friendly and encourages clean, readable code.

**End Goal:** Set up a minimal HTTP server that responds with "Hello, Go World!" and includes a creative endpoint `/hello?name=YourName` for personalized responses.

---

## Overview of the Technology

Go (Golang) is a statically typed, compiled programming language designed at Google. It is widely used for building APIs, web servers, and backend services.

**Where it's used:** Backend development, cloud services, web servers, DevOps tools.

**Real-world example:** Companies like Dropbox and Uber use Go to handle high-performance server-side applications.

---

## System Requirements

* **OS:** Windows, macOS, or Linux
* **Tools/Editors:** VS Code (or any code editor), Terminal/Command Prompt
* **Packages:** None beyond Go standard library for this project

---

## Installation & Setup Instructions

1. Ensure Go is installed and configured.
2. Open terminal in the project directory.
3. Initialize Go modules (if not already done):

   ```bash
   go mod tidy
   ```
4. Run the server:

   ```bash
   go run main.go
   ```
5. Open your browser and go to:

   * [http://localhost:8080](http://localhost:8080) → "Hello, Go World!"
   * [http://localhost:8080/hello?name=YourName](http://localhost:8080/hello?name=YourName) → personalized greeting

*Tip: You can open a second terminal to make changes and restart the server to test new endpoints.*

---

## Minimal Working Example

**Description:** This code creates a simple HTTP server with two endpoints: `/` and `/hello`.

```go
package main

import (
	"fmt"
	"log"
	"net/http"
)

// helloHandler responds with "Hello, Go World!" for the root endpoint
func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello, Go World!")
}

// personalizedHelloHandler responds with "Hello, [Name]!" if a name query is provided
func personalizedHelloHandler(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		name = "there" // default if no name provided
	}
	fmt.Fprintf(w, "Hello, %s!", name)
}

func main() {
	http.HandleFunc("/", helloHandler)
	http.HandleFunc("/hello", personalizedHelloHandler)

	port := ":8080"
	fmt.Println("Server is running at http://localhost" + port)
	fmt.Println("Try visiting http://localhost" + port + "/hello?name=YourName")

	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
```

**Expected Output:**

```
Hello, Go World!
```

Or with the personalized endpoint:

```
Hello, Abby!
```

---

## AI Prompt Journal & Learning Reflections

### Prompt 1:

```
Give me a step-by-step guide to create a minimal HTTP server in Go that responds with "Hello World".
```

**AI Response Summary:** Provided code using `net/http`, explained handler functions and server setup.
**Reflection:** AI helped scaffold a working server quickly, clarified server routing, and made understanding beginners’ steps easier.

### Prompt 2:

```
How can I run a Go project in VS Code and ensure modules are initialized correctly?
```

**AI Response Summary:** Explained `go mod init`, `go run main.go`, and module requirements.
**Reflection:** Avoided common Go errors and ensured project runs smoothly, giving confidence for first-time users.

---

## Common Issues & Fixes

* **Port already in use:** Change `port := ":8080"` to another number in `main.go`.
* **Go not installed:** Install from [https://golang.org/dl/](https://golang.org/dl/).
* **Module not initialized:** Run `go mod tidy` to set up dependencies.
* **Server not responding:** Check terminal for logs; ensure correct file path.

---

## Peer Testing & Iteration

* Shared project with a peer for testing.
* Confirmed the server runs correctly on their machine with no errors.
* Iterated on instructions: added a note to run 'go mod tidy' before starting.
* Added creative endpoint `/hello?name=YourName` to demonstrate personalization and creativity.

---

## References & Resources

* [Official Go documentation](https://go.dev/doc/)
* [Net/http package docs](https://pkg.go.dev/net/http)
* [Go Modules](https://go.dev/doc/modules)

---

## Notes & Next Steps for Creativity

* Add more endpoints for different types of responses (JSON, jokes, etc.).
* Extend the personalized endpoint to accept multiple query parameters.
* Compare Go’s server setup with another language (Python Flask, Node.js) to see differences.
* Take screenshots of terminal and browser output to make documentation visually clear.

In summary, this Toolkit.md includes **objectives, AI reflections, system requirements, working example with detailed explanations, testing & iteration, creative endpoint, references, and next-step suggestions**.
