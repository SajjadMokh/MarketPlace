package handler

import (
	"MarketPlace/logging"
	"MarketPlace/services"
	"MarketPlace/validations"

	"net/http"

	"github.com/gin-gonic/gin"
)


func SendOtpHandler(c *gin.Context) {
	var req OTPRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		logging.GetLogger().Warnw("invalid otp request body", "error", err)
		c.JSON(http.StatusBadRequest, Response{
			Valid:   false,
			Message: "درخواست نامعتبر",
		})
		return
	}

	if !validations.CheckIranianMobile(req.Phone) {
		logging.GetLogger().Warnw("invalid mobile format","phone", logging.MaskPhone(req.Phone))
		c.JSON(http.StatusBadRequest, Response{
			Valid:   false,
			Message: "شماره موبایل معتبر نیست",
		})
		return
	}

	if err := services.SendOTP(req.Phone); err != nil {
		HandleServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, Response{
		Valid:   true,
		Message: "کد OTP ارسال شد",
	})
}
