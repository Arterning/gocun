package storage

import (
	"io"
)

type Backend interface {
	Put(bucket, key string, data io.Reader, size int64) error
	Get(bucket, key string) (io.ReadCloser, error)
	Delete(bucket, key string) error
	Exists(bucket, key string) bool
	PutPart(bucket, key, uploadID string, partNumber int, data io.Reader, size int64) (string, error)
	GetPart(bucket, key, uploadID string, partNumber int) (io.ReadCloser, error)
	CompletePart(bucket, key, uploadID string) error
	AbortMultipart(bucket, key, uploadID string) error
}
