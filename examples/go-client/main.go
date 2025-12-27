package main

import (
	"bytes"
	"fmt"
	"io"
	"log"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"
)

const (
	endpoint  = "http://localhost:9000"
	region    = "us-east-1"
	accessKey = "your-access-key"
	secretKey = "your-secret-key"
	bucket    = "test-bucket"
)

func main() {
	sess := session.Must(session.NewSession(&aws.Config{
		Region:           aws.String(region),
		Endpoint:         aws.String(endpoint),
		Credentials:      credentials.NewStaticCredentials(accessKey, secretKey, ""),
		S3ForcePathStyle: aws.Bool(true),
	}))

	svc := s3.New(sess)

	fmt.Println("=== Gocun S3 API 测试（使用 AWS SDK for Go）===")
	fmt.Println()

	fmt.Println("1. 列出所有桶:")
	listBuckets(svc)

	fmt.Println("\n2. 创建桶:")
	createBucket(svc, bucket)

	fmt.Println("\n3. 上传对象:")
	putObject(svc, bucket, "test.txt", "Hello, Gocun from Go SDK!")

	fmt.Println("\n4. 列出桶中的对象:")
	listObjects(svc, bucket)

	fmt.Println("\n5. 获取对象:")
	getObject(svc, bucket, "test.txt")

	fmt.Println("\n6. 删除对象:")
	deleteObject(svc, bucket, "test.txt")

	fmt.Println("\n7. 删除桶:")
	deleteBucket(svc, bucket)

	fmt.Println("\n测试完成！")
}

func listBuckets(svc *s3.S3) {
	result, err := svc.ListBuckets(&s3.ListBucketsInput{})
	if err != nil {
		log.Printf("列出桶失败: %v", err)
		return
	}

	fmt.Printf("找到 %d 个桶:\n", len(result.Buckets))
	for _, bucket := range result.Buckets {
		fmt.Printf("  - %s (创建时间: %s)\n", *bucket.Name, bucket.CreationDate)
	}
}

func createBucket(svc *s3.S3, bucket string) {
	_, err := svc.CreateBucket(&s3.CreateBucketInput{
		Bucket: aws.String(bucket),
	})
	if err != nil {
		log.Printf("创建桶失败: %v", err)
		return
	}
	fmt.Printf("成功创建桶: %s\n", bucket)
}

func putObject(svc *s3.S3, bucket, key, content string) {
	_, err := svc.PutObject(&s3.PutObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
		Body:   bytes.NewReader([]byte(content)),
	})
	if err != nil {
		log.Printf("上传对象失败: %v", err)
		return
	}
	fmt.Printf("成功上传对象: %s/%s\n", bucket, key)
}

func listObjects(svc *s3.S3, bucket string) {
	result, err := svc.ListObjects(&s3.ListObjectsInput{
		Bucket: aws.String(bucket),
	})
	if err != nil {
		log.Printf("列出对象失败: %v", err)
		return
	}

	fmt.Printf("找到 %d 个对象:\n", len(result.Contents))
	for _, obj := range result.Contents {
		fmt.Printf("  - %s (大小: %d bytes, 最后修改: %s)\n",
			*obj.Key, *obj.Size, obj.LastModified)
	}
}

func getObject(svc *s3.S3, bucket, key string) {
	result, err := svc.GetObject(&s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		log.Printf("获取对象失败: %v", err)
		return
	}
	defer result.Body.Close()

	body, err := io.ReadAll(result.Body)
	if err != nil {
		log.Printf("读取对象内容失败: %v", err)
		return
	}

	fmt.Printf("成功获取对象 %s/%s:\n", bucket, key)
	fmt.Printf("内容: %s\n", string(body))
}

func deleteObject(svc *s3.S3, bucket, key string) {
	_, err := svc.DeleteObject(&s3.DeleteObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		log.Printf("删除对象失败: %v", err)
		return
	}
	fmt.Printf("成功删除对象: %s/%s\n", bucket, key)
}

func deleteBucket(svc *s3.S3, bucket string) {
	_, err := svc.DeleteBucket(&s3.DeleteBucketInput{
		Bucket: aws.String(bucket),
	})
	if err != nil {
		log.Printf("删除桶失败: %v", err)
		return
	}
	fmt.Printf("成功删除桶: %s\n", bucket)
}
