package middleware

import "github.com/gin-gonic/gin"

//AdminMiddleware allows only admin users
func AdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		//read role from gin context
		roleValue, exists := c.Get("role")
		if !exists {
			c.JSON(403, gin.H{
				"error": "user role not found",
			})
			c.Abort()
			return
		}
		role, ok := roleValue.(string)
		if !ok {
			c.JSON(403, gin.H{
				"error": "invalid user role",
			})
			c.Abort()
			return
		}
		//allow only admins
		if role != "admin" {
			c.JSON(404, gin.H{
				"error": "admin access required",
			})
			c.Abort()
			return
		}
		//continue to controller
		c.Next()
	}
}
