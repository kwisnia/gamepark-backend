package uploader

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func createTestFileHeader(t *testing.T, fieldName, fileName string, content []byte) multipart.FileHeader {
	t.Helper()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile(fieldName, fileName)
	if err != nil {
		t.Fatalf("CreateFormFile: %v", err)
	}
	if _, err := part.Write(content); err != nil {
		t.Fatalf("part.Write: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("writer.Close: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/upload", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	if err := req.ParseMultipartForm(32 << 20); err != nil {
		t.Fatalf("ParseMultipartForm: %v", err)
	}
	_, header, err := req.FormFile(fieldName)
	if err != nil {
		t.Fatalf("FormFile: %v", err)
	}
	return *header
}

func TestUploadFile_ValidPNG(t *testing.T) {
	uploadDir := t.TempDir()
	publicURL := "https://gamepark-api.duckdns.org/uploads"
	t.Setenv("UPLOAD_DIR", uploadDir)
	t.Setenv("UPLOAD_PUBLIC_URL", publicURL+"/")

	// Minimal valid 1x1 PNG header + bytes recognized by http.DetectContentType
	pngBytes := []byte{
		0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A,
		0x00, 0x00, 0x00, 0x0D, 0x49, 0x48, 0x44, 0x52,
		0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x06, 0x00, 0x00, 0x00, 0x1F, 0x15, 0xC4, 0x89,
	}

	fh := createTestFileHeader(t, "image", "avatar.png", pngBytes)
	gotURL, err := UploadFile(fh)
	if err != nil {
		t.Fatalf("UploadFile returned unexpected error: %v", err)
	}

	if !strings.HasPrefix(gotURL, publicURL+"/") {
		t.Fatalf("expected URL prefix %q, got %q", publicURL+"/", gotURL)
	}
	if !strings.HasSuffix(gotURL, ".png") {
		t.Fatalf("expected .png suffix, got %q", gotURL)
	}

	savedName := strings.TrimPrefix(gotURL, publicURL+"/")
	savedPath := filepath.Join(uploadDir, savedName)
	savedBytes, err := os.ReadFile(savedPath)
	if err != nil {
		t.Fatalf("expected saved file at %s: %v", savedPath, err)
	}
	if !bytes.Equal(savedBytes, pngBytes) {
		t.Fatalf("saved bytes mismatch: got %d bytes, want %d bytes", len(savedBytes), len(pngBytes))
	}
}

func TestUploadFile_RejectsNonImage(t *testing.T) {
	t.Setenv("UPLOAD_DIR", t.TempDir())
	t.Setenv("UPLOAD_PUBLIC_URL", "https://gamepark-api.duckdns.org/uploads")

	fh := createTestFileHeader(t, "image", "bad.html", []byte("<html><script>alert(1)</script></html>"))
	if _, err := UploadFile(fh); err == nil || !strings.Contains(err.Error(), "invalid file type") {
		t.Fatalf("expected invalid file type error, got %v", err)
	}
}

func TestUploadFile_RejectsOversized(t *testing.T) {
	t.Setenv("UPLOAD_DIR", t.TempDir())
	t.Setenv("UPLOAD_PUBLIC_URL", "https://gamepark-api.duckdns.org/uploads")

	fh := createTestFileHeader(t, "image", "tiny.png", []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A})
	fh.Size = maxUploadBytes + 1

	if _, err := UploadFile(fh); err == nil || !strings.Contains(err.Error(), "too big") {
		t.Fatalf("expected too big error, got %v", err)
	}
}
