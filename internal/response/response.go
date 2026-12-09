package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Body[T any] struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    T      `json:"data"`
}

// JSON 是所有响应的唯一出口。HTTP 状态码与业务 code 是两个维度：
// HTTP 表达传输层结果，code 表达业务结果，调用方需要判断两次。
func JSON[T any](c *gin.Context, httpStatus int, code int, message string, data T) {
	c.JSON(httpStatus, Body[T]{
		Code:    code,
		Message: message,
		Data:    data,
	})
}

func Success[T any](c *gin.Context, data T) {
	JSON(c, http.StatusOK, 0, "ok", data)
}

func Error(c *gin.Context, httpStatus int, code int, message string) {
	JSON[any](c, httpStatus, code, message, nil)
}
