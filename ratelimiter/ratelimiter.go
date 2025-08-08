// file: ratelimiter/ratelimiter.go
package ratelimiter

import (
	"net"
	"net/http"
	"sync"
	"time"
)

// record 用來記錄單一 key 在目前時間窗內的請求次數與重設時間
type record struct {
	count     int
	resetTime time.Time
}

// 新增模式選項
const (
	ModeFixed   = "fixed"
	ModeSliding = "sliding"
)

// RateLimiter 為通用限流器
type RateLimiter struct {
	limit       int           // 單一 key 可允許的最大次數
	window      time.Duration // 時間窗大小
	mode        string        // 限流模式：fixed 或 sliding
	mu          sync.Mutex
	records     map[string]*record
	cleanupTick *time.Ticker
}

// New 建立新的 RateLimiter，並啟動背景程式定期清理過期紀錄。
func New(limit int, window time.Duration, mode string) *RateLimiter {
	if mode != ModeFixed && mode != ModeSliding {
		mode = ModeFixed // 預設為固定窗口模式
	}

	rl := &RateLimiter{
		limit:       limit,
		window:      window,
		mode:        mode,
		records:     make(map[string]*record),
		cleanupTick: time.NewTicker(window),
	}

	// 週期性清理，避免記憶體不斷成長
	go func() {
		for range rl.cleanupTick.C {
			rl.cleanup()
		}
	}()
	return rl
}

// Allow 回傳是否允許 (true=可以繼續, false=超量)
func (rl *RateLimiter) Allow(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	rec, ok := rl.records[key]
	if !ok || now.After(rec.resetTime) {
		// 首次見到 key，或時間窗已過；重設
		rl.records[key] = &record{
			count:     1,
			resetTime: now.Add(rl.window),
		}
		return true
	}

	if rl.mode == ModeSliding {
		// 滑動窗口邏輯
		elapsed := rl.window - rec.resetTime.Sub(now)
		remaining := float64(rl.limit) * (float64(elapsed) / float64(rl.window))
		if float64(rec.count) < remaining {
			rec.count++
			return true
		}
		return false
	}

	// 固定窗口邏輯
	if rec.count < rl.limit {
		rec.count++
		return true
	}
	return false
}

// cleanup 移除已過期的 key
func (rl *RateLimiter) cleanup() {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	for k, v := range rl.records {
		if now.After(v.resetTime) {
			delete(rl.records, k)
		}
	}
}

// =====================================
// HTTP 範例中介層 (middleware) 用法
// =====================================

// LimiterGroup 將多個維度的限制器包成一組
type LimiterGroup struct {
	ByUser    *RateLimiter
	ByIP      *RateLimiter
	ByService *RateLimiter
}

// Middleware 回傳一個 http.Handler，封裝限流邏輯
func (lg *LimiterGroup) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID := r.Header.Get("X-User-Id") // 視需求決定如何取得 UserId
		ip, _, _ := net.SplitHostPort(r.RemoteAddr)
		service := r.URL.Path // 以路徑作為服務/資源識別

		if userID != "" && !lg.ByUser.Allow(userID) {
			http.Error(w, "Too Many Requests (user)", http.StatusTooManyRequests)
			return
		}
		if !lg.ByIP.Allow(ip) {
			http.Error(w, "Too Many Requests (ip)", http.StatusTooManyRequests)
			return
		}
		if !lg.ByService.Allow(service) {
			http.Error(w, "Too Many Requests (service)", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}
