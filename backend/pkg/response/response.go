package response

import "github.com/gin-gonic/gin"

type Response struct {
	Success 	bool		`json: "success"`
	Message 	string		`json: "message"`
	Data 		interface{} `json: "data, omitempty"`
	Error 		string 		`json: "error, omitempty"` 
}

func Success(c *gin.Context, code int, m string, data interface{}) {
	c.JSON(code, Response{
		Success: true,
		Message: m,
		Data: data,
	})
}

func Error(c *gin.Context, code int, m string, err string) {
	c.JSON(code, Response{
		Success: false,
		Message: m,
		Error: err,
	})
}