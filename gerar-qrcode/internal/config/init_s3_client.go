package config

import (
	"context"
	"os"

	awscfg "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func InitS3Client() (*s3.Client, error) {
	cfg, err := awscfg.LoadDefaultConfig(context.TODO())

	if err != nil {
		return nil, err
	}

	return s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.EndpointResolver = s3.EndpointResolverFromURL(os.Getenv("AWS_ENDPOINT_URL"))
		o.UsePathStyle = true
	}), nil
}
