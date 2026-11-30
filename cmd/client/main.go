package main

import (
	"github.com/HIJKLMOON/lighthouse/internal/service/friend"
	"github.com/HIJKLMOON/lighthouse/internal/service/setting"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": friend.GetName()})
	})
	r.POST("/stream", setting.StreamHandler)
	r.Run("127.0.0.1:8080")
}
