package awss3

import (
	"context"
	"fmt"
	"govtech/boilerplate/config/toml"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

var client *s3.Client

func init() {
	region := toml.GetConfig().Awss3.Region
	AWS_ACCESS := toml.GetConfig().Awss3.AWS_ACCESS
	AWS_SECRET := toml.GetConfig().Awss3.AWS_SECRET
	fmt.Println(region, AWS_ACCESS, AWS_SECRET)

	// Check if the region is valid
	if region == "" {
		panic("AWS region is not configured or is empty")
	}

	// Create a static credentials provider
	creds := aws.NewCredentialsCache(credentials.NewStaticCredentialsProvider(AWS_ACCESS, AWS_SECRET, ""))

	// Create S3 client options with custom credentials
	options := s3.Options{
		Region:      region,
		Credentials: creds,
		// UseAccelerate: true,
	}

	// Create an S3 client
	client = s3.New(options)

	// Example usage: List buckets
	result, err := client.ListBuckets(context.TODO(), &s3.ListBucketsInput{})
	if err != nil {
		fmt.Println(err)
	}

	// Print bucket names
	for _, bucket := range result.Buckets {
		fmt.Printf("Bucket: %s", *bucket.Name)
	}
}

func GetAwss3() *s3.Client {
	return client
}
