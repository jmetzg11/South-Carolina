package main

import "net/http"

func home(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello, South Carolina"))
}

func geography(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Geography goes here"))
}

func representation(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Representation goes here"))
}
