package handler

import (
	"net/http"
	"time"

	"MarketPlace/logging"
	"MarketPlace/services"

	"github.com/gin-gonic/gin"
)

func LogoutHandler(c *gin.Context) {
	tokenStr, err := c.Cookie("auth_token")
	if err != nil {
		logging.GetLogger().Warnw("auth token cookie not found", "error", err)
		c.JSON(http.StatusUnauthorized, Response{
			Valid:   false,
			Message: "توکن یافت نشد",
		})
		return
	}

	claims, err := services.ValidateJWT(tokenStr)
	if err != nil {
		logging.GetLogger().Warnw("invalid auth token on logout", "error", err)
		c.JSON(http.StatusUnauthorized, Response{
			Valid:   false,
			Message: "توکن نامعتبر است",
		})
		return
	}

	jti := claims.ID
	exp := claims.ExpiresAt.Time
	ttl := time.Until(exp)

	if ttl > 0 {
		if err := services.BlacklistToken(jti, ttl); err != nil {
			logging.GetLogger().Errorw("failed to blacklist token", "jti", jti, "error", err)
			c.JSON(http.StatusInternalServerError, Response{
				Valid:   false,
				Message: "خطا در خروج از حساب",
			})
			return
		}
	}

	c.SetCookie("auth_token", "", -1, "/", "", true, true)
	c.SetCookie("refresh_token", "", -1, "/", "", true, true)

	logging.GetLogger().Infow("user logged out successfully", "phone", logging.MaskPhone(claims.Phone), "jti", "***")

	c.JSON(http.StatusOK, Response{
		Valid:   true,
		Message: "خروج با موفقیت انجام شد",
	})
}
