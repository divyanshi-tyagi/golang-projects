/*
Responsibilities of Auth Middleware

It should:

✅ Read the Authorization header
✅ Check if it starts with Bearer
✅ Extract the JWT
✅ Validate the JWT
✅ Extract UserID, Email and Role
✅ Store them in Gin Context
✅ Call the next handler
*/
package middleware

import (
	"strings"
	"todo-app/config"
	"todo-app/utils"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		//read authorization header
		authHeader := c.GetHeader("authorization")
		if authHeader == "" {
			c.JSON(404, gin.H{
				"error": "authorization header is required",
			})
			c.Abort()
			return
		}
		//check bearer format
		if !strings.HasPrefix(authHeader, "Bearer ") {
			c.JSON(403, gin.H{
				"error": "invalid authorization header",
			})
			c.Abort()
			return
		}

		//extract token
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")

		//validate token
		claims, err := utils.ValidateToken(
			tokenString,
			cfg.JWT.Secret,
		)
		if err != nil {
			c.JSON(404, gin.H{
				"error": "invalid or expired token",
			})
			c.Abort()
			return
		}
		//store usre information in Gin context
		c.Set("userID", claims.UserID) //c.Set() avoids querying the database on every request just to identify the current user
		/*userID := c.MustGet*/
		c.Set("email", claims.Email)
		c.Set("role", claims.Role)

		//continue to next middleware/controller
		c.Next()
	}
}
