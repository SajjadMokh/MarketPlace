package handler

import (
	"MarketPlace/logging"
	"MarketPlace/services"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

func HandleServiceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrPhoneBlocked):
		c.JSON(http.StatusForbidden, Response{
			Valid:   false,
			Message: "شماره شما به دلیل تلاش‌های ناموفق موقتاً بلاک شده است",
		})

	case errors.Is(err, services.ErrOTPTooSoon):
		c.JSON(http.StatusTooManyRequests, Response{
			Valid:   false,
			Message: "لطفاً حداقل ۳۰ ثانیه بین درخواست‌ها فاصله بگذارید",
		})

	case errors.Is(err, services.ErrOTPLimitReached):
		c.JSON(http.StatusTooManyRequests, Response{
			Valid:   false,
			Message: "حداکثر تعداد ارسال OTP در یک ساعت انجام شده است",
		})

	case errors.Is(err, services.ErrOTPGenerate):
		logging.GetLogger().Errorw("otp generation failed", "error", err)
		c.JSON(http.StatusInternalServerError, Response{
			Valid:   false,
			Message: "خطا در تولید کد تایید",
		})

	case errors.Is(err, services.ErrOTPSave):
		logging.GetLogger().Errorw("otp save failed", "error", err)
		c.JSON(http.StatusInternalServerError, Response{
			Valid:   false,
			Message: "خطا در ذخیره کد تایید",
		})

	case errors.Is(err, services.ErrOTPExpired):
		c.JSON(http.StatusBadRequest, Response{
			Valid:   false,
			Message: "کد تایید منقضی شده یا موجود نیست",
		})

	case errors.Is(err, services.ErrOTPInvalid):
		c.JSON(http.StatusBadRequest, Response{
			Valid:   false,
			Message: "کد تایید نادرست است",
		})

	case errors.Is(err, services.ErrOTPBlocked):
		c.JSON(http.StatusForbidden, Response{
			Valid:   false,
			Message: "شماره شما به دلیل ۳ بار ورود اشتباه موقتاً بلاک شده است",
		})

	case errors.Is(err, services.ErrUserSave):
		logging.GetLogger().Errorw("user save failed", "error", err)
		c.JSON(http.StatusInternalServerError, Response{
			Valid:   false,
			Message: "خطا در ثبت کاربر",
		})

	case errors.Is(err, services.ErrUserFetch):
		logging.GetLogger().Errorw("user fetch failed", "error", err)
		c.JSON(http.StatusInternalServerError, Response{
			Valid:   false,
			Message: "خطا در دریافت اطلاعات کاربر",
		})

	case errors.Is(err, services.ErrAccessToken):
		logging.GetLogger().Errorw("access token generation failed", "error", err)
		c.JSON(http.StatusInternalServerError, Response{
			Valid:   false,
			Message: "خطا در ساخت توکن دسترسی",
		})

	case errors.Is(err, services.ErrRefreshToken):
		logging.GetLogger().Errorw("refresh token generation failed", "error", err)
		c.JSON(http.StatusInternalServerError, Response{
			Valid:   false,
			Message: "خطا در ساخت رفرش توکن",
		})

	case errors.Is(err, services.ErrDataFetch):
		c.JSON(http.StatusInternalServerError, Response{
			Valid:   false,
			Message: "خطا در دریافت اطلاعات",
		})
	case errors.Is(err, services.ErrDataFetch):
		logging.GetLogger().Errorw("data fetch failed", "error", err)
		c.JSON(http.StatusInternalServerError, Response{
			Valid:   false,
			Message: "خطا در دریافت اطلاعات",
		})
	case errors.Is(err, services.ErrCityNotFound):
		c.JSON(http.StatusBadRequest, Response{
			Valid:   false,
			Message: "شهر انتخاب‌شده یافت نشد",
		})
	case errors.Is(err, services.ErrCategoryNotFound):
		c.JSON(http.StatusBadRequest, Response{
			Valid:   false,
			Message: "دسته‌بندی انتخاب‌شده یافت نشد",
		})
	case errors.Is(err, services.ErrListingCreate):
		logging.GetLogger().Errorw("listing creation failed", "error", err)
		c.JSON(http.StatusInternalServerError, Response{
			Valid:   false,
			Message: "خطا در ثبت آگهی",
		})

	default:
		logging.GetLogger().Errorw("unhandled service error", "error", err)
		c.JSON(http.StatusInternalServerError, Response{
			Valid:   false,
			Message: "خطای داخلی سرور",
		})
	}
}
