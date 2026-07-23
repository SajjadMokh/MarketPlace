package services

import (
	"MarketPlace/cache"
	"MarketPlace/data/db"
	"MarketPlace/data/model"
	"MarketPlace/logging"
	"MarketPlace/pkg/metrics"
	"MarketPlace/utils"
	"fmt"
	"time"

	"gorm.io/gorm"
)

func SendOTP(phone string) error {

	logger := logging.GetLogger()

	if cache.IsPhoneBlocked(phone) {
		logger.Warnw(
			"phone temporarily blocked",
			"phone",
			logging.MaskPhone(phone),
		)
		return ErrPhoneBlocked
	}

	if !cache.CanSendOTP(phone) {
		logger.Warnw(
			"otp request too soon",
			"phone",
			logging.MaskPhone(phone),
		)
		return ErrOTPTooSoon
	}

	if cache.OTPRequestCount(phone) >= 5 {
		logger.Warnw(
			"otp request limit reached",
			"phone",
			logging.MaskPhone(phone),
		)
		return ErrOTPLimitReached
	}

	otp, err := utils.GenerateOTP()
	if err != nil {
		logger.Errorw(
			"failed to generate OTP",
			"phone",
			logging.MaskPhone(phone),
			"error",
			err,
		)

		return fmt.Errorf("%w: %v", ErrOTPGenerate, err)
	}

	if err := cache.SetOTP(phone, otp); err != nil {
		logger.Errorw(
			"failed to save OTP in cache",
			"phone",
			logging.MaskPhone(phone),
			"error",
			err,
		)

		return fmt.Errorf("%w: %v", ErrOTPSave, err)
	}

	fmt.Println("...........................", otp, "...........................")

	cache.MarkOTPSent(phone)
	cache.IncrementOTPRequest(phone)
	metrics.OtpSent.Inc()

	logger.Infow(
		"otp generated successfully",
		"phone",
		logging.MaskPhone(phone),
	)

	return nil
}

func VerifyOTP(phone, otp string) error {

	logger := logging.GetLogger()

	if cache.IsPhoneBlocked(phone) {

		metrics.LoginAttempts.
			WithLabelValues("fail").
			Inc()

		logger.Warnw(
			"phone is blocked due to failed attempts",
			"phone",
			logging.MaskPhone(phone),
		)

		return ErrPhoneBlocked
	}


	storedOTP, err := cache.GetOTP(phone)

	if err != nil {

		metrics.LoginAttempts.
			WithLabelValues("fail").
			Inc()

		logger.Warnw(
			"otp not found or expired",
			"phone",
			logging.MaskPhone(phone),
			"error",
			err,
		)

		return ErrOTPExpired
	}


	if storedOTP != otp {

		metrics.LoginAttempts.
			WithLabelValues("fail").
			Inc()


		cache.IncrementFailedAttempts(phone)

		failedAttempts := cache.GetFailedAttempts(phone)


		logger.Warnw(
			"otp mismatch",
			"phone",
			logging.MaskPhone(phone),
			"failed_attempts",
			failedAttempts,
		)


		if failedAttempts >= 3 {

			cache.BlockPhone(phone)


			logger.Warnw(
				"phone blocked due to repeated otp failures",
				"phone",
				logging.MaskPhone(phone),
			)


			return ErrOTPBlocked
		}


		return ErrOTPInvalid
	}


	cache.DeleteOTP(phone)
	cache.ResetFailedAttempts(phone)


	metrics.LoginAttempts.
		WithLabelValues("success").
		Inc()


	logger.Infow(
		"otp verified successfully",
		"phone",
		logging.MaskPhone(phone),
	)


	return nil
}




func UserRole(phone string) string {

	if phone == "09911732328" {
		return "admin"
	}

	return "user"
}

func UpdateOrCreateUser(phone, role string) (*model.User, error) {

	logger := logging.GetLogger()

	database := db.GetDb()

	var user model.User

	err := database.Where("phone = ?", phone).First(&user).Error

	if err == gorm.ErrRecordNotFound {

		user = model.User{
			Phone:     phone,
			Role:      role,
			CreatedAt: time.Now(),
		}

		if err := database.Create(&user).Error; err != nil {

			logger.Errorw(
				"Error creating new user",
				"phone",
				logging.MaskPhone(phone),
				"error",
				err,
			)

			return nil, err
		}

		logger.Infow(
			"New user created",
			"phone",
			logging.MaskPhone(phone),
			"role",
			role,
		)

		return &user, nil
	}

	if err != nil {

		logger.Errorw(
			"Error fetching user",
			"phone",
			logging.MaskPhone(phone),
			"error",
			err,
		)

		return nil, err
	}

	database.Model(&user).Update(
		"last_login",
		time.Now(),
	)

	logger.Infow(
		"User login time updated",
		"phone",
		logging.MaskPhone(phone),
	)

	return &user, nil
}

func GetUserByPhone(phone string) (*model.User, error) {

	logger := logging.GetLogger()

	database := db.GetDb()

	var user model.User

	if err := database.Where("phone = ?", phone).First(&user).Error; err != nil {

		logger.Errorw(
			"failed to fetch user",
			"phone",
			logging.MaskPhone(phone),
			"error",
			err,
		)

		return nil, err
	}

	return &user, nil
}
