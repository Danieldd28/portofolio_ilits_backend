package response

import "github.com/gin-gonic/gin"


type Envelope struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Meta    interface{} `json:"meta,omitempty"`
}


func JSON(c *gin.Context, status int, message string, data interface{}, meta interface{}) {
	c.JSON(status, Envelope{
		Success: status < 400,
		Message: message,
		Data:    data,
		Meta:    meta,
	})
}


func Success(c *gin.Context, data interface{}) {
	JSON(c, 200, "", data, nil)
}


func Created(c *gin.Context, data interface{}) {
	JSON(c, 201, "", data, nil)
}


func NoContent(c *gin.Context) {
	c.Status(204)
}


func Error(c *gin.Context, status int, message string, details interface{}) {
	JSON(c, status, message, details, nil)
}
