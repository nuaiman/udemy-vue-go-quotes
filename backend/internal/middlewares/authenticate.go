package middlewares

import (
	"backend/internal/utils"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func Authenticate(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" || !strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
		utils.JSON(c, http.StatusUnauthorized, false, "Unauthorized", nil)
		c.Abort()
		return
	}

	accessToken := strings.TrimSpace(authHeader[7:])

	userId, err := utils.VerifyJWT(accessToken)
	if err != nil {
		utils.JSON(c, http.StatusUnauthorized, false, "Unauthorized", nil)
		c.Abort()
		return
	}

	c.Set("userId", userId)
	c.Next()
}
