package main

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// "github.com/99designs/gqlgen//config"

func main() {
	bucket := "qwertyuiop4809283092"
	listFiles(bucket)

}

func listFiles(bucket string) {
	cfg, _ := config.LoadDefaultConfig(context.TODO())
	client := s3.NewFromConfig(cfg)
	resp, _ := client.ListObjectsV2(context.TODO(), &s3.ListObjectsV2Input{
		Bucket: &bucket,
	})
	for _, item := range resp.Contents {
		fmt.Println("DATA----", *item.Key)
	}
}
