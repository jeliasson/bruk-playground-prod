package main

import (
	"log"
	"net/http"
)

const addr = ":7890"

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Write([]byte("bruk-playground-prod\n"))
	})
	return mux
}

func main() {
	log.Fatal(http.ListenAndServe(addr, handler()))
}
