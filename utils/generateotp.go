package utils

import (
	"crypto/rand"
	"math/big"
)

func GenerateOTP() (string, error) {
	const digits = "0123456789"
	const length = 6
	otp := make([]byte, length)

	for i := 0; i < length; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(digits))))
		if err != nil {
			return "", err
		}
		otp[i] = digits[n.Int64()]
	}

	return string(otp), nil
}
