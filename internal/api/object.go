package api

import (
	"crypto/md5"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"gocun/internal/metadata"
	"gocun/internal/storage"
	"gocun/pkg/s3types"
)

type ObjectHandler struct {
	metaStore *metadata.Store
	storage   storage.Backend
}

func NewObjectHandler(metaStore *metadata.Store, storage storage.Backend) *ObjectHandler {
	return &ObjectHandler{
		metaStore: metaStore,
		storage:   storage,
	}
}

func (h *ObjectHandler) PutObject(w http.ResponseWriter, r *http.Request, bucketName, objectKey string) {
	_, err := h.metaStore.GetBucket(bucketName)
	if err != nil {
		writeErrorResponse(w, "NoSuchBucket", "The specified bucket does not exist", http.StatusNotFound)
		return
	}

	contentLength := r.ContentLength
	if contentLength < 0 {
		writeErrorResponse(w, "MissingContentLength", "You must provide the Content-Length HTTP header", http.StatusLengthRequired)
		return
	}

	hash := md5.New()
	teeReader := io.TeeReader(r.Body, hash)

	if err := h.storage.Put(bucketName, objectKey, teeReader, contentLength); err != nil {
		writeErrorResponse(w, "InternalError", err.Error(), http.StatusInternalServerError)
		return
	}

	etag := fmt.Sprintf("%x", hash.Sum(nil))

	obj := &s3types.Object{
		Key:          objectKey,
		Bucket:       bucketName,
		Size:         contentLength,
		ETag:         etag,
		ContentType:  r.Header.Get("Content-Type"),
		LastModified: time.Now(),
		Metadata:     make(map[string]string),
	}

	for key, values := range r.Header {
		if strings.HasPrefix(strings.ToLower(key), "x-amz-meta-") {
			metaKey := strings.TrimPrefix(strings.ToLower(key), "x-amz-meta-")
			obj.Metadata[metaKey] = values[0]
		}
	}

	if err := h.metaStore.PutObject(obj); err != nil {
		h.storage.Delete(bucketName, objectKey)
		writeErrorResponse(w, "InternalError", err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("ETag", fmt.Sprintf("\"%s\"", etag))
	w.WriteHeader(http.StatusOK)
}

func (h *ObjectHandler) GetObject(w http.ResponseWriter, r *http.Request, bucketName, objectKey string) {
	obj, err := h.metaStore.GetObject(bucketName, objectKey)
	if err != nil {
		if strings.Contains(err.Error(), "does not exist") {
			writeErrorResponse(w, "NoSuchKey", "The specified key does not exist", http.StatusNotFound)
		} else {
			writeErrorResponse(w, "InternalError", err.Error(), http.StatusInternalServerError)
		}
		return
	}

	reader, err := h.storage.Get(bucketName, objectKey)
	if err != nil {
		writeErrorResponse(w, "InternalError", err.Error(), http.StatusInternalServerError)
		return
	}
	defer reader.Close()

	w.Header().Set("Content-Type", obj.ContentType)
	w.Header().Set("Content-Length", strconv.FormatInt(obj.Size, 10))
	w.Header().Set("ETag", fmt.Sprintf("\"%s\"", obj.ETag))
	w.Header().Set("Last-Modified", obj.LastModified.Format(http.TimeFormat))

	for key, value := range obj.Metadata {
		w.Header().Set("x-amz-meta-"+key, value)
	}

	w.WriteHeader(http.StatusOK)
	io.Copy(w, reader)
}

func (h *ObjectHandler) HeadObject(w http.ResponseWriter, r *http.Request, bucketName, objectKey string) {
	obj, err := h.metaStore.GetObject(bucketName, objectKey)
	if err != nil {
		if strings.Contains(err.Error(), "does not exist") {
			w.WriteHeader(http.StatusNotFound)
		} else {
			w.WriteHeader(http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", obj.ContentType)
	w.Header().Set("Content-Length", strconv.FormatInt(obj.Size, 10))
	w.Header().Set("ETag", fmt.Sprintf("\"%s\"", obj.ETag))
	w.Header().Set("Last-Modified", obj.LastModified.Format(http.TimeFormat))

	for key, value := range obj.Metadata {
		w.Header().Set("x-amz-meta-"+key, value)
	}

	w.WriteHeader(http.StatusOK)
}

func (h *ObjectHandler) DeleteObject(w http.ResponseWriter, r *http.Request, bucketName, objectKey string) {
	if err := h.storage.Delete(bucketName, objectKey); err != nil {
		if !strings.Contains(err.Error(), "does not exist") {
			writeErrorResponse(w, "InternalError", err.Error(), http.StatusInternalServerError)
			return
		}
	}

	if err := h.metaStore.DeleteObject(bucketName, objectKey); err != nil {
		if !strings.Contains(err.Error(), "does not exist") {
			writeErrorResponse(w, "InternalError", err.Error(), http.StatusInternalServerError)
			return
		}
	}

	w.WriteHeader(http.StatusNoContent)
}
