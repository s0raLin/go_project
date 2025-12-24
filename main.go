package main

import (
	"gin_study/result"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.GET("/index", func(c *gin.Context) {
		result.OkWithMsg(c, "响应成功")
	})

	r.Run(":8080")
}
