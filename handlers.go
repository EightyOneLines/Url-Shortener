package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
	"log"
)

type Message struct {
	Text string `json:"text"`
	Code int    `json:"code"`
}
type ShortenRequest struct {
	URL string `json:"url"`
}

type ShortenResponse struct {
	Code     string `json:"code"`
	ShortURL string `json:"short_url"`
}


func shorten(w http.ResponseWriter, r *http.Request) {
	var req ShortenRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {	
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}

	if req.URL == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "url is required"})
		return
	}

	if !strings.HasPrefix(req.URL, "http://") && !strings.HasPrefix(req.URL, "https://") {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "url must start with http:// or https://"})
		return
	}

	res, err := db.Exec(
	"INSERT INTO urls (original_url, user_id) VALUES (?, ?)",
	req.URL, userIDFrom(r),
	)
	id, _ := res.LastInsertId()
	code := toBase62(int(id))

	_, err = db.Exec("UPDATE urls SET code = ? WHERE id = ?", code, id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not save"})
		return
	}

	writeJSON(w, http.StatusCreated, ShortenResponse{
		Code:     code,
		ShortURL: "http://localhost:8080/" + code,
	})
}

func redirect(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")

	original, ok := cacheGet(code)
	if !ok {
		err := db.QueryRow("SELECT original_url FROM urls WHERE code = ?", code).Scan(&original)
		if err == sql.ErrNoRows {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "short URL not found"})
			return
		}
		if err != nil {
			log.Println("redirect query:", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "server error"})
			return
		}
		cacheSet(code, original)
	}

	recordClick(code)
	http.Redirect(w, r, original, http.StatusFound)
}

func stats(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")

	var original string
	var clicks int
	err := db.QueryRow(
		"SELECT original_url, clicks FROM urls WHERE code = ?", code,
	).Scan(&original, &clicks)

	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "short URL not found"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "server error"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"code":         code,
		"original_url": original,
		"clicks":       clicks,
	})
}

func hello(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello from Go!")
}

func health(w http.ResponseWriter, r *http.Request) {
	msg := Message{Text: "ok", Code: 200}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(msg)
}

func currentTime(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"time": time.Now().Format(time.RFC3339),
	})
}

func add(w http.ResponseWriter, r *http.Request) {
	aStr := r.URL.Query().Get("a") // "3" (always a string)
	bStr := r.URL.Query().Get("b")

	a, err := strconv.Atoi(aStr)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "a must be a number"})
		return // don't forget this, or the code keeps running
	}

	b, err := strconv.Atoi(bStr)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "b must be a number"})
		return // don't forget this, or the code keeps running
	}

	writeJSON(w, http.StatusOK, map[string]int{"sum": a + b})

}

func myURLs(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query(
		"SELECT code, original_url, clicks FROM urls WHERE user_id = ? ORDER BY id DESC",
		userIDFrom(r),
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "server error"})
		return
	}
	defer rows.Close()

	type item struct {
		Code        string `json:"code"`
		OriginalURL string `json:"original_url"`
		Clicks      int    `json:"clicks"`
	}
	list := []item{} // not nil, so JSON is [] instead of null

	for rows.Next() {
		var it item
		if err := rows.Scan(&it.Code, &it.OriginalURL, &it.Clicks); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "server error"})
			return
		}
		list = append(list, it)
	}
	if err := rows.Err(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "server error"})
		return
	}

	writeJSON(w, http.StatusOK, list)
}

func deleteURL(w http.ResponseWriter, r *http.Request) {
	res, err := db.Exec(
		"DELETE FROM urls WHERE code = ? AND user_id = ?",
		r.PathValue("code"), userIDFrom(r),
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "server error"})
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	cacheDelete(r.PathValue("code"))
	writeJSON(w, http.StatusOK, map[string]string{"message": "deleted"})
}