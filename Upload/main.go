package main

import (
	"context"
	"fmt"
	"log"
	"os"

	// "github.com/99designs/gqlgen//config"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func main() {
	bucket := "qwertyuiop4809283092"
	key := "golanganddevops/devops.txt"
	filepath := "devops.txt"
	err := uploadToS3(bucket, key, filepath)
	if err != nil {
		log.Fatal("Upload failed")
	}
	fmt.Println("Uploaded successfully")
}

func uploadToS3(bucket, key, filepath string) error {
	cfg, err := config.LoadDefaultConfig(context.TODO())
	if err != nil {
		return err
	}
	client := s3.NewFromConfig(cfg)
	file, err := os.Open(filepath)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = client.PutObject(context.TODO(), &s3.PutObjectInput{
		Bucket: &bucket,
		Key:    &key,
		Body:   file,
	})
	return err
}
