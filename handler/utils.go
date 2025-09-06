package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func respWithJSON(w http.ResponseWriter, data any) {
	if data != nil {
		resp, err := json.Marshal(data)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			fmt.Printf("[Error] failed to marshal data to JSON: %v\n", err)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Header().Set("Content-Type", "application/json")
		w.Write(resp)
	} else {
		w.WriteHeader(http.StatusNoContent)
	}
}

func handleUnmatchURL(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
	fmt.Printf("[Warn] unsupported method %s in URL %s\n", r.Method, r.URL.Path)
}
