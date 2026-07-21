package services

import (
	"crypto/rsa"
	"errors"
	"os"
	"time"

	"MarketPlace/data/model"
	"MarketPlace/utils"

	"github.com/golang-jwt/jwt/v5"
)

var privateKey *rsa.PrivateKey
var publicKey *rsa.PublicKey

// بارگذاری کلیدها هنگام راه‌اندازی سرور
func InitJWTKeys(privatePath, publicPath string) error {

	privateExists := fileExists(privatePath)
	publicExists := fileExists(publicPath)

	if !privateExists || !publicExists {
		err := utils.GenerateAndSaveKeys(privatePath, publicPath)
		if err != nil {
			return err
		}
	}

	privateData, err := os.ReadFile(privatePath)
	if err != nil {
		return err
	}

	privateKey, err = jwt.ParseRSAPrivateKeyFromPEM(privateData)
	if err != nil {
		return err
	}

	publicData, err := os.ReadFile(publicPath)
	if err != nil {
		return err
	}

	publicKey, err = jwt.ParseRSAPublicKeyFromPEM(publicData)
	if err != nil {
		return err
	}

	return nil
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// 🔹 این تابع یه توکن جدید می‌سازه برای کاربری که شماره تلفن و نقشش مشخصه
func GenerateJWT(userID uint, phone, role string) (string, error) {
	claims := model.CustomClaims{
		UserID: userID,
		Phone:  phone,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ID:        utils.GenerateJTI(),
			Issuer:    "your-app",
			Audience:  []string{"your-client"},
			Subject:   phone,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	return token.SignedString(privateKey)
}

// اعتبارسنجی JWT با کلید عمومی
func ValidateJWT(tokenStr string) (*model.CustomClaims, error) {

	claims := &model.CustomClaims{}

	token, err := jwt.ParseWithClaims(
		tokenStr,
		claims,
		func(token *jwt.Token) (interface{}, error) {

			if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
				return nil, errors.New("invalid signing method")
			}

			return publicKey, nil
		},
	)

	if err != nil || !token.Valid {
		return nil, err
	}

	return claims, nil
}
