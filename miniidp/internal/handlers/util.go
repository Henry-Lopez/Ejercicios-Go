package handlers

import "net/http"

func setJSON(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
}
