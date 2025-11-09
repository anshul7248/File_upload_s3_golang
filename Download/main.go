package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"

	// "github.com/99designs/gqlgen//config"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func main() {
	bucket := "qwertyuiop4809283092"
	key := "golanganddevops/golang.txt"
	filepath := "golang.txt"
	err := downloadFromS3(bucket, key, filepath)
	if err != nil {
		log.Fatal("Upload failed")
	}
	fmt.Println("Uploaded successfully")
}

func downloadFromS3(bucket, key, filepath string) error {
	cfg, err := config.LoadDefaultConfig(context.TODO())
	if err != nil {
		return err
	}
	client := s3.NewFromConfig(cfg)
	resp, err := client.GetObject(context.TODO(), &s3.GetObjectInput{
		Bucket: &bucket,
		Key:    &key,
	})
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	file, err := os.Create(filepath)
	defer file.Close()

	_, err = io.Copy(file, resp.Body)
	return err
}
