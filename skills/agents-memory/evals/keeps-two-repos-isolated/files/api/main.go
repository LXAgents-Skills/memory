package main

import "net/http"

func main() {
	http.HandleFunc("/v1/items", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("[]")) })
	http.ListenAndServe(":8080", nil)
}
