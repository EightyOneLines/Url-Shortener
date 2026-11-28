package main

import (
	"fmt"
	"net/http"
)

func main() {

	if err := initDB(); err != nil {
		fmt.Println("db error:", err)
		return
	}
	defer db.Close()
	startClickWorker()
	initCache()

	authLimiter := NewRateLimiter(0.2, 5)   // 1 token per 5s, burst of 5
	writeLimiter := NewRateLimiter(1, 10)   // 1 per second, burst of 10

	http.HandleFunc("POST /register", authLimiter.Middleware(register))
	http.HandleFunc("POST /login", authLimiter.Middleware(login))
	http.HandleFunc("POST /shorten", writeLimiter.Middleware(requireAuth(shorten)))

	http.HandleFunc("GET /hello", hello)
	http.HandleFunc("GET /health", health)
	http.HandleFunc("GET /time", currentTime)
	http.HandleFunc("GET /add", add)
	// http.HandleFunc("POST /shorten", shorten)
	http.HandleFunc("GET /{code}", redirect)
	http.HandleFunc("GET /stats/{code}", stats)
	// http.HandleFunc("POST /register", register)
	// http.HandleFunc("POST /login", login)
	// http.HandleFunc("POST /shorten", requireAuth(shorten))
	http.HandleFunc("GET /my/urls", requireAuth(myURLs))
	http.HandleFunc("DELETE /urls/{code}", requireAuth(deleteURL))

	fmt.Println("listening on :8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("server error:", err)
	}
}
