package middleware

import (
	"log"

	"github.com/gin-gonic/gin"
)

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) > 0 {
			err := c.Errors.Last()
			log.Printf("Error: %v", err.Error())

			if !c.Writer.Written() {
				c.JSON(500, gin.H{
					"code":    500,
					"message": "Internal server error",
				})
			}
		}
	}
}
