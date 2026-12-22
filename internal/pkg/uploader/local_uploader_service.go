package uploader

import (
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/kwisnia/inzynierka-backend/internal/pkg/config"
)

const maxUploadBytes int64 = 10_000_000

var allowedImageExts = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/gif":  ".gif",
	"image/webp": ".webp",
}

// UploadDir returns the filesystem directory where uploaded files are stored.
func UploadDir() string {
	dir := strings.TrimSpace(config.GetEnv("UPLOAD_DIR"))
	if dir == "" {
		return "./uploads"
	}
	return dir
}

// UploadPublicURL returns the base URL prefix used to access uploaded files.
func UploadPublicURL() string {
	base := strings.TrimRight(strings.TrimSpace(config.GetEnv("UPLOAD_PUBLIC_URL")), "/")
	if base == "" {
		return "http://localhost:8080/uploads"
	}
	return base
}

// UploadFile validates a multipart image upload, saves it to UploadDir, and returns its public URL.
func UploadFile(file multipart.FileHeader) (string, error) {
	if file.Size > maxUploadBytes {
		return "", fmt.Errorf("provided file is too big")
	}

	fileContent, err := file.Open()
	if err != nil {
		return "", err
	}
	defer func() {
		if closeErr := fileContent.Close(); closeErr != nil {
			fmt.Println(closeErr)
		}
	}()

	headerBuf := make([]byte, 512)
	n, err := fileContent.Read(headerBuf)
	if err != nil && err != io.EOF {
		return "", err
	}
	detectedType := http.DetectContentType(headerBuf[:n])
	ext, ok := allowedImageExts[detectedType]
	if !ok {
		return "", fmt.Errorf("invalid file type")
	}
	if _, err := fileContent.Seek(0, io.SeekStart); err != nil {
		return "", err
	}

	dir := UploadDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}

	filename := uuid.NewString() + ext
	dstPath := filepath.Join(dir, filename)
	dst, err := os.Create(dstPath)
	if err != nil {
		return "", err
	}

	written, copyErr := io.Copy(dst, io.LimitReader(fileContent, maxUploadBytes+1))
	closeErr := dst.Close()
	if copyErr != nil {
		_ = os.Remove(dstPath)
		return "", copyErr
	}
	if closeErr != nil {
		_ = os.Remove(dstPath)
		return "", closeErr
	}
	if written > maxUploadBytes {
		_ = os.Remove(dstPath)
		return "", fmt.Errorf("provided file is too big")
	}

	return UploadPublicURL() + "/" + filename, nil
}
