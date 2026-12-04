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

func Success[T any](c *gin.Context, data T) {
	c.JSON(http.StatusOK, Body[T]{
		Code:    0,
		Message: "ok",
		Data:    data,
	})
}

func Error(c *gin.Context, httpStatus int, code int, message string) {
	c.JSON(httpStatus, Body[any]{
		Code:    code,
		Message: message,
		Data:    nil,
	})
}
