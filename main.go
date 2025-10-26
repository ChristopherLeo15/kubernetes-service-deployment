package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"
)

// Structure of the JSON that the server sends back.
type response struct {
	Message   string `json:"message"`
	Pod       string `json:"pod,omitempty"`
	Timestamp string `json:"timestamp"`
}

func main() {
	// Read a custom message from an environment variable.
	message := os.Getenv("APP_MESSAGE")
	if message == "" {
		message = "Hello from my Kubernetes mini project!"
	}

	// Kubernetes will automatically set the HOSTNAME variable with the pod name.
	pod := os.Getenv("HOSTNAME")

	// Allow the server port to be changed using the PORT variable.
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte(
			"Welcome to my Kubernetes mini project!\n" +
				"Try visiting: /api/hello or /api/hello?name=YourName\n" +
				"Health check: /healthz\n",
		))
	})

	// Health endpoint for the container.
	http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	// Main endpoint that returns a JSON message.
	http.HandleFunc("/api/hello", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		name := r.URL.Query().Get("name")
		message := message
		if name != "" {
			message = "Hello, " + name + "! Welcome to my Kubernetes mini project."
		}

		resp := response{
			Message:   message,
			Pod:       pod,
			Timestamp: time.Now().Format(time.RFC3339),
		}

		_ = json.NewEncoder(w).Encode(resp)
	})

	log.Printf("Server running on port %s\n", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}