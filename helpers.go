package main

import (
	"encoding/json"
	"net/http"
)

const alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func toBase62(n int) string {
	if n == 0 {
		return string(alphabet[0])
	}
	res := ""
	for n > 0 {
		res = string(alphabet[n%62]) + res
		n /= 62
	}
	return res
}