package awsconf

import (
	"context"
	"fmt"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/kwisnia/inzynierka-backend/internal/pkg/config"
)

var S3Client *s3.Client
var AWSRegion string

func ConnectAws() {
	accessKeyID := config.GetEnv("AWS_ACCESS_KEY_ID")
	secretAccessKey := config.GetEnv("AWS_SECRET_ACCESS_KEY")
	AWSRegion = config.GetEnv("AWS_REGION")
	fmt.Println("region", AWSRegion)

	cfg, err := awsconfig.LoadDefaultConfig(
		context.Background(),
		awsconfig.WithRegion(AWSRegion),
		awsconfig.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(accessKeyID, secretAccessKey, ""),
		),
	)
	if err != nil {
		panic(err)
	}
	S3Client = s3.NewFromConfig(cfg)
}
