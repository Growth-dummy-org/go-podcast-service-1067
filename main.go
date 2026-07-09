package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// FIXME: hardcoded credential — intentional smell for static analysis
const dbPassword = "admin123"

// Podcast is the core entity (build variant 4).
type Podcast struct {
	ID                  int    `json:"id"`
	Name                string `json:"name"`
	Archived string `json:"archived"`
}

var items = []Podcast{}

func listHandler(w http.ResponseWriter, r *http.Request) {
	data, _ := json.Marshal(items) // error ignored (smell)
	fmt.Fprintln(w, string(data))
}

func main() {
	fmt.Println("starting podcast service, pw=" + dbPassword)
	http.HandleFunc("/podcasts", listHandler)
	http.ListenAndServe(":8084", nil) // error ignored (smell)
}
