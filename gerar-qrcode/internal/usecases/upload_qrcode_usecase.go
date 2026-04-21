package usecases

import (
	"bytes"
	"context"
	"fmt"
	"net/url"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/google/uuid"
)

type UploadQrCodeImgUseCase interface {
	Execute(qrCodeBytes []byte) (string, error)
}

type UploadQrCodeImgUseCaseImpl struct {
	bucket   string
	s3Client *s3.Client
}

func (u *UploadQrCodeImgUseCaseImpl) Execute(qrCodeBytes []byte) (string, error) {

	randomUUID := uuid.New()

	filenameKey := fmt.Sprintf("%s.png", randomUUID.String())

	_, err := u.s3Client.PutObject(context.TODO(), &s3.PutObjectInput{
		Bucket: aws.String(u.bucket),
		Key:    aws.String(filenameKey),
		Body:   bytes.NewReader(qrCodeBytes),
	})

	if err != nil {
		return "", fmt.Errorf("failed to upload QR code image: %w", err)
	}

	url, err := url.Parse(fmt.Sprintf("https://localhost:9000/%s/%s", u.bucket, filenameKey))

	if err != nil {
		return "", fmt.Errorf("failed to parse QR code image URL: %w", err)
	}

	return url.Redacted(), nil
}

func NewUploadQrCodeImgUseCase(client *s3.Client, bucket string) UploadQrCodeImgUseCase {
	return &UploadQrCodeImgUseCaseImpl{
		bucket:   bucket,
		s3Client: client,
	}
}
