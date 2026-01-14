package main

import (
	"io"
	"log"
	"net/http"
)

func main() {	

	mux := http.NewServeMux()

	mux.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request){
		io.WriteString(w, "Hello")
	})

	s := &http.Server{
		Addr: ":8080",
		Handler: mux,
		MaxHeaderBytes: 1 << 20,
	}

	log.Fatal(s.ListenAndServe())
}
