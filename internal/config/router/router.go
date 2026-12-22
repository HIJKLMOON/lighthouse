package router

import (
	"database/sql"
	"os"

	"github.com/HIJKLMOON/lighthouse/internal/service/phone"
	"github.com/HIJKLMOON/lighthouse/internal/service/setting"
	"github.com/gin-gonic/gin"
)

func UseRouter(r *gin.Engine, db *sql.DB) {
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Jhon"})
	})
	r.POST("/stream", setting.StreamHandler)
	// 新增手机信息；前端经 /api 代理访问时请求 /api/phone
	r.POST("/phone", phone.CreateHandler(db))

	// 本地默认只监听回环地址；容器里用 HTTP_ADDR=0.0.0.0:55556 覆盖。
	var addr = os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = "127.0.0.1:55556"
	}

	r.Run(addr)
}
