package services

import (
	"MarketPlace/cache"
	"MarketPlace/data/db"
	"MarketPlace/data/model"
	"MarketPlace/logging"
	"MarketPlace/utils"
	"fmt"
	"time"

	"gorm.io/gorm"
)

func SendOTP(phone string) error {
	logger := logging.GetLogger()

	if cache.IsPhoneBlocked(phone) {
		logger.Warnw("phone temporarily blocked", "phone", phone)
		return ErrPhoneBlocked
	}

	if !cache.CanSendOTP(phone) {
		logger.Warnw("otp request too soon", "phone", phone)
		return ErrOTPTooSoon
	}

	if cache.OTPRequestCount(phone) >= 5 {
		logger.Warnw("otp request limit reached", "phone", phone)
		return ErrOTPLimitReached
	}

	otp, err := utils.GenerateOTP()
	if err != nil {
		logger.Errorw("failed to generate OTP", "phone", phone, "error", err)
		return fmt.Errorf("%w: %v", ErrOTPGenerate, err)
	}

	if err := cache.SetOTP(phone, otp); err != nil {
		logger.Errorw("failed to save OTP in cache", "phone", phone, "error", err)
		return fmt.Errorf("%w: %v", ErrOTPSave, err)
	}
	fmt.Println("...........................", otp, "...........................") // فعلا سرویس پیامک نداریم

	cache.MarkOTPSent(phone)
	cache.IncrementOTPRequest(phone)

	logger.Infow("otp generated successfully", "phone", phone)

	return nil
}

func VerifyOTP(phone, otp string) error {
	logger := logging.GetLogger()

	if cache.IsPhoneBlocked(phone) {
		logger.Warnw("phone is blocked due to failed attempts", "phone", phone)
		return ErrPhoneBlocked
	}

	storedOTP, err := cache.GetOTP(phone)
	if err != nil {
		logger.Warnw("otp not found or expired", "phone", phone, "error", err)
		return ErrOTPExpired
	}

	if storedOTP != otp {
		cache.IncrementFailedAttempts(phone)

		failedAttempts := cache.GetFailedAttempts(phone)

		logger.Warnw(
			"otp mismatch",
			"phone", phone,
			"failed_attempts", failedAttempts,
		)

		if failedAttempts >= 3 {
			cache.BlockPhone(phone)
			logger.Warnw("phone blocked due to repeated otp failures", "phone", phone)
			return ErrOTPBlocked
		}

		return ErrOTPInvalid
	}

	cache.DeleteOTP(phone)
	cache.ResetFailedAttempts(phone)

	logger.Infow("otp verified successfully", "phone", phone)

	return nil
}

func UserRole(phone string) string {
	if phone == "09911732328" {
		return "admin"
	} else {
		return "user"
	}
}

func UpdateOrCreateUser(phone, role string) (*model.User, error) {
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
			logging.GetLogger().Errorw("Error creating new user", "phone", phone, "error", err)
			return nil, err
		}
		logging.GetLogger().Infow("New user created", "phone", phone, "role", role)
		return &user, nil
	}

	if err != nil {
		logging.GetLogger().Errorw("Error fetching user", "phone", phone, "error", err)
		return nil, err
	}

	database.Model(&user).Update("last_login", time.Now())
	logging.GetLogger().Infow("User login time updated", "phone", phone)
	return &user, nil
}
func GetUserByPhone(phone string) (*model.User, error) {
	var user model.User

	database := db.GetDb()

	if err := database.Where("phone = ?", phone).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}
