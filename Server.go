package main

import (
	"italygpt/api"
	"net/http"
)

func main() {
	http.HandleFunc("/prompt", api.Prompt)
	http.HandleFunc("/init", api.Init)
	_ = http.ListenAndServe(":3000", nil)
}
