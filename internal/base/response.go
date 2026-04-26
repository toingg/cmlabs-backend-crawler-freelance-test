package base

import "github.com/gin-gonic/gin"

// ResponseStd adalah standard structure untuk semua response.
type ResponseStd struct {
	Status     string      `json:"status"`
	StatusCode int         `json:"status_code"`
	Message    string      `json:"message"`
	Data       interface{} `json:"data,omitempty"`
	Error      string      `json:"error,omitempty"`
}

// SuccessResponse helper untuk success response.
func SuccessResponse(c *gin.Context, statusCode int, message string, data interface{}) {
	c.JSON(statusCode, ResponseStd{
		Status:     "success",
		StatusCode: statusCode,
		Message:    message,
		Data:       data,
	})
}

// ErrorResponse helper untuk error response.
func ErrorResponse(c *gin.Context, statusCode int, message string, err error) {
	errMsg := ""
	if err != nil {
		errMsg = err.Error()
	}

	c.JSON(statusCode, ResponseStd{
		Status:     "error",
		StatusCode: statusCode,
		Message:    message,
		Error:      errMsg,
	})
}
