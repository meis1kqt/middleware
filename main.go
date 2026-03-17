package main

import (
	"fmt"
	"net/http"
)


func main(){
	mux := http.NewServeMux()

	mux.HandleFunc("/public", public)
	mux.HandleFunc("/private", authMiddleware(private))
	

	http.ListenAndServe(":8080", mux)
}


func public(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "public") 
}
func private(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "private") 
}


func authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("Authorization")
		if token == "" {
			w.WriteHeader(http.StatusUnauthorized)
			return 
		}
		next(w, r)
	}
}
