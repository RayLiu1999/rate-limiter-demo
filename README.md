# Rate Limiter

這是一個簡單的限流器實作，提供固定窗口 (Fixed Window) 和滑動窗口 (Sliding Window) 兩種模式，並包含 HTTP 中介層 (Middleware) 的範例。

## 功能

- **固定窗口模式 (Fixed Window)**：在固定的時間窗內限制請求次數。
- **滑動窗口模式 (Sliding Window)**：根據滑動時間窗動態計算允許的請求次數。
- **HTTP 中介層**：提供基於使用者、IP 和服務的限流範例。

## 結構

```
rate-limiter/
├── go.mod
├── main.go
└── ratelimiter/
    └── ratelimiter.go
```

## 使用方式

### 建立 RateLimiter

```go
import (
	"time"
	"ratelimiter"
)

// 建立固定窗口限流器
rl := ratelimiter.New(10, time.Minute, ratelimiter.ModeFixed)

// 建立滑動窗口限流器
rl := ratelimiter.New(10, time.Minute, ratelimiter.ModeSliding)
```

### 檢查是否允許請求

```go
if rl.Allow("user-key") {
	// 允許請求
} else {
	// 超量，拒絕請求
}
```

### HTTP 中介層範例

```go
import (
	"net/http"
	"ratelimiter"
	"time"
)

func main() {
	lg := &ratelimiter.LimiterGroup{
		ByUser:    ratelimiter.New(5, time.Minute, ratelimiter.ModeFixed),
		ByIP:      ratelimiter.New(100, time.Minute, ratelimiter.ModeSliding),
		ByService: ratelimiter.New(50, time.Minute, ratelimiter.ModeFixed),
	}

	http.Handle("/", lg.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello, World!"))
	})))

	http.ListenAndServe(":8080", nil)
}
```

## 注意事項

- 請根據需求調整限流參數，例如 `limit` 和 `window`。
- 滑動窗口模式可能會稍微增加計算成本。

## 授權

此專案採用 MIT 授權。
