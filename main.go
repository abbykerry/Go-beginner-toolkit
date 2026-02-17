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
	name := r.URL.Query().Get("name") // get the 'name' query parameter
	if name == "" {
		name = "there" // default if no name provided
	}
	fmt.Fprintf(w, "Hello, %s!", name)
}

func main() {
	// Register handlers
	http.HandleFunc("/", helloHandler)
	http.HandleFunc("/hello", personalizedHelloHandler)

	// Define the port
	port := ":8080"
	fmt.Println("Server is running at http://localhost" + port)
	fmt.Println("Try visiting http://localhost" + port + "/hello?name=YourName")

	// Start the server
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

