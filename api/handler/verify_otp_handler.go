package handler

import (
	"MarketPlace/logging"
	"MarketPlace/pkg/metrics"
	"MarketPlace/services"
	"MarketPlace/utils"
	"MarketPlace/validations"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func VerifyOtpHandler(c *gin.Context) {
	var req OTPRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		logging.GetLogger().Warnw("invalid verify otp request body", "error", err)
		c.JSON(http.StatusBadRequest, Response{
			Valid:   false,
			Message: "درخواست نامعتبر",
		})
		metrics.LoginAttempts.WithLabelValues("fail").Inc()
		return
	}

	if !validations.CheckIranianMobile(req.Phone) {
		logging.GetLogger().Warnw("invalid mobile format","phone", logging.MaskPhone(req.Phone))
		c.JSON(http.StatusBadRequest, Response{
			Valid:   false,
			Message: "شماره موبایل معتبر نیست",
		})
		metrics.LoginAttempts.WithLabelValues("fail").Inc()
		return
	}

	if req.OTP == "" {
		logging.GetLogger().Warnw("empty otp submitted", "phone", logging.MaskPhone(req.Phone))
		c.JSON(http.StatusBadRequest, Response{
			Valid:   false,
			Message: "کد تایید الزامی است",
		})
		metrics.LoginAttempts.WithLabelValues("fail").Inc()
		return
	}

	if err := services.VerifyOTP(req.Phone, req.OTP); err != nil {
		HandleServiceError(c, err)
		metrics.LoginAttempts.WithLabelValues("fail").Inc()
		return
	}

	role := services.UserRole(req.Phone)

	if _, err := services.UpdateOrCreateUser(req.Phone, role); err != nil {
		logging.GetLogger().Errorw("error creating or updating user", "error", err,"phone", logging.MaskPhone(req.Phone))
		HandleServiceError(c, fmt.Errorf("%w: %v", services.ErrUserSave, err))
		metrics.LoginAttempts.WithLabelValues("fail").Inc()
		return
	}

	user, err := services.GetUserByPhone(req.Phone)
	if err != nil {
		logging.GetLogger().Errorw("error fetching user after creation", "error", err, "phone", logging.MaskPhone(req.Phone))
		HandleServiceError(c, fmt.Errorf("%w: %v", services.ErrUserFetch, err))
		metrics.LoginAttempts.WithLabelValues("fail").Inc()
		return
	}

	accessToken, err := services.GenerateJWT(user.ID, req.Phone, role)
	if err != nil {
		logging.GetLogger().Errorw("error generating access token", "error", err, "phone", logging.MaskPhone(req.Phone))
		HandleServiceError(c, fmt.Errorf("%w: %v", services.ErrAccessToken, err))
		metrics.LoginAttempts.WithLabelValues("fail").Inc()
		return
	}

	refreshToken, err := services.GenerateRefreshToken(req.Phone)
	if err != nil {
		logging.GetLogger().Errorw("error generating refresh token", "error", err, "phone", logging.MaskPhone(req.Phone))
		HandleServiceError(c, fmt.Errorf("%w: %v", services.ErrRefreshToken, err))
		metrics.LoginAttempts.WithLabelValues("fail").Inc()
		return
	}

	utils.SetAuthCookie(c, accessToken, 900)
	utils.SetRefreshCookie(c, refreshToken, 604800)

	logging.GetLogger().Infow("user authenticated and tokens issued", "phone", logging.MaskPhone(req.Phone))
	metrics.LoginAttempts.WithLabelValues("success").Inc()

	c.JSON(http.StatusOK, Response{
		Valid:   true,
		Message: "ورود موفق، توکن‌ها صادر شدند",
	})
}
