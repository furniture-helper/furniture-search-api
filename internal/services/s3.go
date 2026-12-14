package services

import (
	"context"
	"fmt"
	"furniture-search-api/internal/config"
	"io"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type S3Service struct{}

func NewS3Service() *S3Service {
	return &S3Service{}
}

func (s *S3Service) newS3Client(ctx context.Context) (*s3.Client, error) {
	region, err := config.GetS3Region()
	if err != nil {
		return nil, fmt.Errorf("error while getting S3 region: %w", err)
	}

	cfg, err := awsconfig.LoadDefaultConfig(ctx, awsconfig.WithRegion(region))
	if err != nil {
		return nil, fmt.Errorf("unable to load AWS SDK config: %w", err)
	}
	return s3.NewFromConfig(cfg), nil
}

func (s *S3Service) getObjectSignedUrl(ctx context.Context, bucket string, key string) (string, error) {
	s3Client, err := s.newS3Client(ctx)
	if err != nil {
		return "", err
	}

	presignClient := s3.NewPresignClient(s3Client)

	presignedReq, err := presignClient.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket:                     aws.String(bucket),
		Key:                        aws.String(key),
		ResponseContentDisposition: aws.String("inline"),
		ResponseContentType:        aws.String("text/html"),
	}, s3.WithPresignExpires(5*time.Minute))

	if err != nil {
		return "", fmt.Errorf("failed to generate presigned URL: %w", err)
	}

	return presignedReq.URL, nil
}

func (s *S3Service) GetCrawledPageUrl(ctx context.Context, key string) (string, error) {
	bucket, err := config.GetCrawlerStorageS3Bucket()
	if err != nil {
		return "", fmt.Errorf("error while getting crawler stroage S3 bucket: %w", err)
	}
	return s.getObjectSignedUrl(ctx, bucket, key)
}

func (s *S3Service) GetMinimizedPageUrl(ctx context.Context, key string) (string, error) {
	bucket, err := config.GetMinimizedPagesS3Bucket()
	if err != nil {
		return "", fmt.Errorf("error while getting minimized pages S3 bucket: %w", err)
	}

	return s.getObjectSignedUrl(ctx, bucket, key)
}

func (s *S3Service) GetMinimizedPageContent(ctx context.Context, key string) (string, error) {
	bucket, err := config.GetMinimizedPagesS3Bucket()
	if err != nil {
		return "", fmt.Errorf("error while getting minimized pages S3 bucket: %w", err)
	}

	s3Client, err := s.newS3Client(ctx)
	if err != nil {
		return "", err
	}

	object, err := s3Client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return "", fmt.Errorf("failed to get minimized page object: %w", err)
	}
	defer object.Body.Close()

	content, err := io.ReadAll(object.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read minimized page object: %w", err)
	}
	return string(content), nil
}
