package api

import (
	"encoding/xml"
	"fmt"
	"net/http"
	"strings"

	"gocun/internal/metadata"
)

type BucketHandler struct {
	metaStore *metadata.Store
}

func NewBucketHandler(metaStore *metadata.Store) *BucketHandler {
	return &BucketHandler{
		metaStore: metaStore,
	}
}

type ListAllMyBucketsResult struct {
	XMLName xml.Name `xml:"ListAllMyBucketsResult"`
	Owner   Owner    `xml:"Owner"`
	Buckets Buckets  `xml:"Buckets"`
}

type Owner struct {
	ID          string `xml:"ID"`
	DisplayName string `xml:"DisplayName"`
}

type Buckets struct {
	Bucket []*BucketInfo `xml:"Bucket"`
}

type BucketInfo struct {
	Name         string `xml:"Name"`
	CreationDate string `xml:"CreationDate"`
}

func (h *BucketHandler) ListBuckets(w http.ResponseWriter, r *http.Request) {
	buckets, err := h.metaStore.ListBuckets()
	if err != nil {
		writeErrorResponse(w, "InternalError", err.Error(), http.StatusInternalServerError)
		return
	}

	bucketInfos := make([]*BucketInfo, len(buckets))
	for i, bucket := range buckets {
		bucketInfos[i] = &BucketInfo{
			Name:         bucket.Name,
			CreationDate: bucket.CreationDate.Format("2006-01-02T15:04:05.000Z"),
		}
	}

	result := ListAllMyBucketsResult{
		Owner: Owner{
			ID:          "gocun",
			DisplayName: "gocun",
		},
		Buckets: Buckets{
			Bucket: bucketInfos,
		},
	}

	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(http.StatusOK)
	xml.NewEncoder(w).Encode(result)
}

func (h *BucketHandler) CreateBucket(w http.ResponseWriter, r *http.Request, bucketName string) {
	bucketName = strings.TrimPrefix(bucketName, "/")
	bucketName = strings.TrimSuffix(bucketName, "/")

	if bucketName == "" {
		writeErrorResponse(w, "InvalidBucketName", "Bucket name cannot be empty", http.StatusBadRequest)
		return
	}

	if err := h.metaStore.CreateBucket(bucketName); err != nil {
		if strings.Contains(err.Error(), "already exists") {
			writeErrorResponse(w, "BucketAlreadyExists", err.Error(), http.StatusConflict)
		} else {
			writeErrorResponse(w, "InternalError", err.Error(), http.StatusInternalServerError)
		}
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *BucketHandler) DeleteBucket(w http.ResponseWriter, r *http.Request, bucketName string) {
	bucketName = strings.TrimPrefix(bucketName, "/")
	bucketName = strings.TrimSuffix(bucketName, "/")

	if err := h.metaStore.DeleteBucket(bucketName); err != nil {
		if strings.Contains(err.Error(), "does not exist") {
			writeErrorResponse(w, "NoSuchBucket", err.Error(), http.StatusNotFound)
		} else if strings.Contains(err.Error(), "not empty") {
			writeErrorResponse(w, "BucketNotEmpty", err.Error(), http.StatusConflict)
		} else {
			writeErrorResponse(w, "InternalError", err.Error(), http.StatusInternalServerError)
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *BucketHandler) HeadBucket(w http.ResponseWriter, r *http.Request, bucketName string) {
	bucketName = strings.TrimPrefix(bucketName, "/")
	bucketName = strings.TrimSuffix(bucketName, "/")

	_, err := h.metaStore.GetBucket(bucketName)
	if err != nil {
		if strings.Contains(err.Error(), "does not exist") {
			w.WriteHeader(http.StatusNotFound)
		} else {
			w.WriteHeader(http.StatusInternalServerError)
		}
		return
	}

	w.WriteHeader(http.StatusOK)
}

type ListBucketResult struct {
	XMLName     xml.Name       `xml:"ListBucketResult"`
	Name        string         `xml:"Name"`
	Prefix      string         `xml:"Prefix,omitempty"`
	Marker      string         `xml:"Marker,omitempty"`
	MaxKeys     int            `xml:"MaxKeys"`
	IsTruncated bool           `xml:"IsTruncated"`
	Contents    []ObjectInfo   `xml:"Contents"`
}

type ObjectInfo struct {
	Key          string `xml:"Key"`
	LastModified string `xml:"LastModified"`
	ETag         string `xml:"ETag"`
	Size         int64  `xml:"Size"`
	StorageClass string `xml:"StorageClass"`
}

func (h *BucketHandler) ListObjects(w http.ResponseWriter, r *http.Request, bucketName string) {
	bucketName = strings.TrimPrefix(bucketName, "/")
	bucketName = strings.TrimSuffix(bucketName, "/")

	_, err := h.metaStore.GetBucket(bucketName)
	if err != nil {
		writeErrorResponse(w, "NoSuchBucket", "The specified bucket does not exist", http.StatusNotFound)
		return
	}

	prefix := r.URL.Query().Get("prefix")
	maxKeys := 1000
	if mk := r.URL.Query().Get("max-keys"); mk != "" {
		fmt.Sscanf(mk, "%d", &maxKeys)
	}

	objects, err := h.metaStore.ListObjects(bucketName, prefix, maxKeys)
	if err != nil {
		writeErrorResponse(w, "InternalError", err.Error(), http.StatusInternalServerError)
		return
	}

	objectInfos := make([]ObjectInfo, len(objects))
	for i, obj := range objects {
		objectInfos[i] = ObjectInfo{
			Key:          obj.Key,
			LastModified: obj.LastModified.Format("2006-01-02T15:04:05.000Z"),
			ETag:         fmt.Sprintf("\"%s\"", obj.ETag),
			Size:         obj.Size,
			StorageClass: "STANDARD",
		}
	}

	result := ListBucketResult{
		Name:        bucketName,
		Prefix:      prefix,
		MaxKeys:     maxKeys,
		IsTruncated: len(objects) == maxKeys,
		Contents:    objectInfos,
	}

	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(http.StatusOK)
	xml.NewEncoder(w).Encode(result)
}

func writeErrorResponse(w http.ResponseWriter, code, message string, statusCode int) {
	type ErrorResponse struct {
		XMLName xml.Name `xml:"Error"`
		Code    string   `xml:"Code"`
		Message string   `xml:"Message"`
	}

	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(statusCode)
	xml.NewEncoder(w).Encode(ErrorResponse{
		Code:    code,
		Message: message,
	})
}
