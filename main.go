// file: main.go
package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"rate-limiter/ratelimiter"
)

func main() {
	// 依需求設定各維度限制
	lg := &ratelimiter.LimiterGroup{
		ByUser:    ratelimiter.New(100, time.Minute, ratelimiter.ModeSliding),
		ByIP:      ratelimiter.New(200, time.Minute, ratelimiter.ModeFixed),
		ByService: ratelimiter.New(1000, time.Minute, ratelimiter.ModeFixed),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/hello", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Hello, world!")
	})

	// 掛上中介層
	handler := lg.Middleware(mux)

	log.Println("Server on :8080")
	if err := http.ListenAndServe(":8080", handler); err != nil {
		log.Fatal(err)
	}
}
