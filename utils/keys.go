package utils

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"os"
	"path/filepath"

	"github.com/golang-jwt/jwt/v5"
)

func LoadPrivateKey(path string) (*rsa.PrivateKey, error) {
	keyData, err := os.ReadFile(path)
	if err != nil {
		return nil, errors.New("خطا در خواندن کلید خصوصی: " + err.Error())
	}
	privateKey, err := jwt.ParseRSAPrivateKeyFromPEM(keyData)
	if err != nil {
		return nil, errors.New("خطا در پارس کلید خصوصی: " + err.Error())
	}
	return privateKey, nil
}

func LoadPublicKey(path string) (*rsa.PublicKey, error) {
	keyData, err := os.ReadFile(path)
	if err != nil {
		return nil, errors.New("خطا در خواندن کلید عمومی: " + err.Error())
	}
	publicKey, err := jwt.ParseRSAPublicKeyFromPEM(keyData)
	if err != nil {
		return nil, errors.New("خطا در پارس کلید عمومی: " + err.Error())
	}
	return publicKey, nil
}
func GenerateAndSaveKeys(privatePath, publicPath string) error {

	dir := filepath.Dir(privatePath)

	err := os.MkdirAll(dir, 0700)
	if err != nil {
		return err
	}

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return err
	}

	privateFile, err := os.OpenFile(
		privatePath,
		os.O_WRONLY|os.O_CREATE|os.O_TRUNC,
		0600,
	)

	if err != nil {
		return err
	}

	defer privateFile.Close()

	err = pem.Encode(
		privateFile,
		&pem.Block{
			Type:  "RSA PRIVATE KEY",
			Bytes: x509.MarshalPKCS1PrivateKey(key),
		},
	)

	if err != nil {
		return err
	}

	publicFile, err := os.Create(publicPath)

	if err != nil {
		return err
	}

	defer publicFile.Close()

	publicBytes, err := x509.MarshalPKIXPublicKey(
		&key.PublicKey,
	)

	if err != nil {
		return err
	}

	return pem.Encode(
		publicFile,
		&pem.Block{
			Type:  "PUBLIC KEY",
			Bytes: publicBytes,
		},
	)
}
