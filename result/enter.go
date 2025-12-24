package result

import "github.com/gin-gonic/gin"

type Result struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data`
}

func result(c *gin.Context, code int, data any, msg string) {
	c.JSON(code, Result{
		Code: code,
		Msg:  msg,
		Data: data,
	})
}

func Ok(c *gin.Context, data any, msg string) {
	result(c, 200, data, msg)
}

func OkWithData(c *gin.Context, data any) {
	result(c, 200, data, "成功")
}

func OkWithMsg(c *gin.Context, msg string) {
	result(c, 200, nil, msg)
}

func Error(c *gin.Context, msg string) {
	result(c, 500, nil, msg)
}
