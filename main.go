package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	instance := os.Getenv("INSTANCE_NAME")
	if instance == "" {
		hostname, _ := os.Hostname()
		instance = hostname
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintf(w, "hello from instance=%s\n", instance)
		fmt.Fprintf(w, "method=%s path=%s\n", r.Method, r.URL.Path)
		fmt.Fprintf(w, "x-forwarded-for=%s\n", r.Header.Get("X-Forwarded-For"))
		fmt.Fprintf(w, "x-request-id=%s\n", r.Header.Get("X-Request-Id"))
	})

	mux.HandleFunc("/work", func(w http.ResponseWriter, r *http.Request) {
		ms := r.URL.Query().Get("ms")
		if ms == "" {
			ms = "3000"
		}

		var sleepMS int
		fmt.Sscanf(ms, "%d", &sleepMS)

		time.Sleep(time.Duration(sleepMS) * time.Millisecond)

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = fmt.Fprintf(w, "done by instance=%s after %dms\n", instance, sleepMS)
	})

	addr := fmt.Sprintf(":%s", port)

	log.Printf("Listening on %s (instance=%s)", addr, instance)
	log.Fatal(http.ListenAndServe(addr, mux))
}
