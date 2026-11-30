package setting

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func StreamHandler(c *gin.Context) {
	// streamHandler 用 SSE 向客户端持续推送数据。
	//
	// 注意路由前缀：vite 的 /api 代理会剥掉 /api 再转发，所以前端请求
	// POST /api/stream，这里注册的是 /stream。

	flusher, ok := c.Writer.(http.Flusher)
	if !ok {
		c.String(http.StatusInternalServerError, "streaming unsupported")
		return
	}

	var req struct {
		Prompt string `json:"prompt"`
	}
	// 请求体可选，解析失败不影响推送
	_ = c.ShouldBindJSON(&req)
	if req.Prompt == "" {
		req.Prompt = "持续输出的数据"
	}

	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	// 关掉 nginx 一类反向代理的缓冲，否则数据会被积压到连接结束才下发
	c.Writer.Header().Set("X-Accel-Buffering", "no")
	c.Writer.WriteHeader(http.StatusOK)
	// 先 flush 一次响应头，客户端 fetch 才能立刻拿到 response.body
	flusher.Flush()

	// 客户端断开（包括前端 AbortController.abort()）时这个 ctx 会被取消
	ctx := c.Request.Context()

	writeEvent := func(event string, payload any) bool {
		data, err := json.Marshal(payload)
		if err != nil {
			log.Printf("sse: marshal failed: %v", err)
			return false
		}
		// SSE 帧格式：字段行 + 空行结束
		if _, err := fmt.Fprintf(c.Writer, "event: %s\ndata: %s\n\n", event, data); err != nil {
			return false
		}
		flusher.Flush()
		return true
	}

	writeEvent("open", gin.H{"message": "connected", "prompt": req.Prompt})

	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	const total = 20
	for i := 1; i <= total; i++ {
		select {
		case <-ctx.Done():
			log.Println("sse: client disconnected")
			return
		case now := <-ticker.C:
			ok := writeEvent("message", gin.H{
				"seq":     i,
				"content": fmt.Sprintf("%s #%d", req.Prompt, i),
				"time":    now.Format(time.RFC3339Nano),
			})
			if !ok {
				return
			}
		}
	}

	writeEvent("done", gin.H{"message": "stream finished", "total": total})
}
