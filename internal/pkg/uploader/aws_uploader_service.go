package uploader

import (
	"context"
	"fmt"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/google/uuid"
	"github.com/kwisnia/inzynierka-backend/internal/pkg/config/awsconf"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"
)

func UploadFile(bucket string, file multipart.FileHeader) (string, error) {
	if file.Size > 10_000_000 {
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
	if !strings.HasPrefix(detectedType, "image/") {
		return "", fmt.Errorf("invalid file type")
	}
	if _, err := fileContent.Seek(0, io.SeekStart); err != nil {
		return "", err
	}

	ext := strings.TrimPrefix(filepath.Ext(file.Filename), ".")
	key := uuid.NewString()
	if ext != "" {
		key += "." + ext
	}

	_, err = awsconf.S3Client.PutObject(context.Background(), &s3.PutObjectInput{
		Bucket:      aws.String(bucket),
		Key:         aws.String(key),
		ACL:         types.ObjectCannedACLPublicRead,
		Body:        fileContent,
		ContentType: aws.String(detectedType),
	})
	if err != nil {
		return "", err
	}

	location := fmt.Sprintf("https://%s.s3.%s.amazonaws.com/%s", bucket, awsconf.AWSRegion, key)
	return location, nil
}
