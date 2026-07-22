package services

import (
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"time"
)

func SaveUploadedFile(file multipart.File, filename string, uploadDir string) (string, error) {
	if err := os.MkdirAll(uploadDir, os.ModePerm); err != nil {
		return "", err
	}

	ext := filepath.Ext(filename)

	safeFilename := fmt.Sprintf(
		"%d%s",
		time.Now().UnixNano(),
		ext,
	)
	localPath := filepath.Join(uploadDir, safeFilename)

	dst, err := os.Create(localPath)
	if err != nil {
		return "", err
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		return "", err
	}

	return "/uploads/" + safeFilename, nil
}
