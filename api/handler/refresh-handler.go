package handler

import (
	"MarketPlace/logging"
	"MarketPlace/services"
	"MarketPlace/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

func RefreshTokenHandler(c *gin.Context) {
	refreshToken, err := utils.GetRefreshCookie(c)
	if err != nil || refreshToken == "" {
		logging.GetLogger().Warnw("missing refresh token cookie")
		c.JSON(http.StatusUnauthorized, Response{
			Valid:   false,
			Message: "رفرش توکن یافت نشد",
		})
		return
	}

	phone, err := services.ValidateRefreshToken(refreshToken)
	if err != nil {
		logging.GetLogger().Warnw("invalid refresh token")
		c.JSON(http.StatusUnauthorized, Response{
			Valid:   false,
			Message: "رفرش توکن نامعتبر است",
		})
		return
	}

	// ۲. فرستادن مستقیم متغیر phone به دیتابیس
	user, err := services.GetUserByPhone(phone)
	if err != nil {
		logging.GetLogger().Errorw("user not found for refresh token", "error", err, "phone", logging.MaskPhone(phone))

		c.JSON(http.StatusUnauthorized, Response{
			Valid:   false,
			Message: "کاربر یافت نشد",
		})
		return
	}

	newAccessToken, err := services.GenerateJWT(user.ID, user.Phone, user.Role)
	if err != nil {
		logging.GetLogger().Errorw("failed to generate access token", "error", err)
		c.JSON(http.StatusInternalServerError, Response{
			Valid:   false,
			Message: "خطا در ساخت توکن جدید",
		})
		return
	}

	utils.SetAuthCookie(c, newAccessToken, 900) // 15 دقیقه

	logging.GetLogger().Infow("access token refreshed", "phone", logging.MaskPhone(user.Phone))

	c.JSON(http.StatusOK, Response{
		Valid:   true,
		Message: "توکن جدید صادر شد",
	})
}
