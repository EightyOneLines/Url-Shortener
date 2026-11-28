package main

import (
	"log"
	"time"
)

var clickCh = make(chan string, 1000) // buffered queue of short codes

// called by the redirect handler; never blocks
func recordClick(code string) {
	select {
	case clickCh <- code:
	default:
		log.Println("click queue full, dropping click for", code)
	}
}

func startClickWorker() {
	go func() {
		counts := map[string]int{}
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case code := <-clickCh:
				counts[code]++
			case <-ticker.C:
				if len(counts) > 0 {
					flushClicks(counts)
					counts = map[string]int{}
				}
			}
		}
	}()
}

func flushClicks(counts map[string]int) {
	tx, err := db.Begin()
	if err != nil {
		log.Println("flush begin:", err)
		return
	}
	for code, n := range counts {
		if _, err := tx.Exec("UPDATE urls SET clicks = clicks + ? WHERE code = ?", n, code); err != nil {
			log.Println("flush update:", err)
			tx.Rollback()
			return
		}
	}
	if err := tx.Commit(); err != nil {
		log.Println("flush commit:", err)
	}
}