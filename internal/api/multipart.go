package api

import (
	"crypto/md5"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"gocun/internal/metadata"
	"gocun/internal/storage"
	"gocun/pkg/s3types"

	"github.com/google/uuid"
)

type MultipartHandler struct {
	metaStore *metadata.Store
	storage   storage.Backend
}

func NewMultipartHandler(metaStore *metadata.Store, storage storage.Backend) *MultipartHandler {
	return &MultipartHandler{
		metaStore: metaStore,
		storage:   storage,
	}
}

type InitiateMultipartUploadResult struct {
	XMLName  xml.Name `xml:"InitiateMultipartUploadResult"`
	Bucket   string   `xml:"Bucket"`
	Key      string   `xml:"Key"`
	UploadId string   `xml:"UploadId"`
}

func (h *MultipartHandler) InitiateMultipartUpload(w http.ResponseWriter, r *http.Request, bucketName, objectKey string) {
	_, err := h.metaStore.GetBucket(bucketName)
	if err != nil {
		writeErrorResponse(w, "NoSuchBucket", "The specified bucket does not exist", http.StatusNotFound)
		return
	}

	uploadID := uuid.New().String()

	upload := &s3types.MultipartUpload{
		UploadID:  uploadID,
		Bucket:    bucketName,
		Key:       objectKey,
		Initiated: time.Now(),
		Parts:     []s3types.Part{},
	}

	if err := h.metaStore.CreateMultipartUpload(upload); err != nil {
		writeErrorResponse(w, "InternalError", err.Error(), http.StatusInternalServerError)
		return
	}

	result := InitiateMultipartUploadResult{
		Bucket:   bucketName,
		Key:      objectKey,
		UploadId: uploadID,
	}

	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(http.StatusOK)
	xml.NewEncoder(w).Encode(result)
}

type CopyPartResult struct {
	XMLName      xml.Name `xml:"CopyPartResult"`
	ETag         string   `xml:"ETag"`
	LastModified string   `xml:"LastModified"`
}

func (h *MultipartHandler) UploadPart(w http.ResponseWriter, r *http.Request, bucketName, objectKey, uploadID string, partNumber int) {
	upload, err := h.metaStore.GetMultipartUpload(uploadID)
	if err != nil {
		writeErrorResponse(w, "NoSuchUpload", "The specified upload does not exist", http.StatusNotFound)
		return
	}

	if upload.Bucket != bucketName || upload.Key != objectKey {
		writeErrorResponse(w, "InvalidRequest", "Bucket or key does not match", http.StatusBadRequest)
		return
	}

	contentLength := r.ContentLength
	if contentLength < 0 {
		writeErrorResponse(w, "MissingContentLength", "You must provide the Content-Length HTTP header", http.StatusLengthRequired)
		return
	}

	hash := md5.New()
	teeReader := io.TeeReader(r.Body, hash)

	etag, err := h.storage.PutPart(bucketName, objectKey, uploadID, partNumber, teeReader, contentLength)
	if err != nil {
		writeErrorResponse(w, "InternalError", err.Error(), http.StatusInternalServerError)
		return
	}

	part := s3types.Part{
		PartNumber:   partNumber,
		ETag:         etag,
		Size:         contentLength,
		LastModified: time.Now(),
	}

	found := false
	for i, p := range upload.Parts {
		if p.PartNumber == partNumber {
			upload.Parts[i] = part
			found = true
			break
		}
	}
	if !found {
		upload.Parts = append(upload.Parts, part)
	}

	sort.Slice(upload.Parts, func(i, j int) bool {
		return upload.Parts[i].PartNumber < upload.Parts[j].PartNumber
	})

	if err := h.metaStore.UpdateMultipartUpload(upload); err != nil {
		writeErrorResponse(w, "InternalError", err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("ETag", fmt.Sprintf("\"%s\"", etag))
	w.WriteHeader(http.StatusOK)
}

type CompleteMultipartUploadRequest struct {
	XMLName xml.Name       `xml:"CompleteMultipartUpload"`
	Parts   []CompletePart `xml:"Part"`
}

type CompletePart struct {
	PartNumber int    `xml:"PartNumber"`
	ETag       string `xml:"ETag"`
}

type CompleteMultipartUploadResult struct {
	XMLName  xml.Name `xml:"CompleteMultipartUploadResult"`
	Location string   `xml:"Location"`
	Bucket   string   `xml:"Bucket"`
	Key      string   `xml:"Key"`
	ETag     string   `xml:"ETag"`
}

func (h *MultipartHandler) CompleteMultipartUpload(w http.ResponseWriter, r *http.Request, bucketName, objectKey, uploadID string) {
	upload, err := h.metaStore.GetMultipartUpload(uploadID)
	if err != nil {
		writeErrorResponse(w, "NoSuchUpload", "The specified upload does not exist", http.StatusNotFound)
		return
	}

	var req CompleteMultipartUploadRequest
	if err := xml.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErrorResponse(w, "MalformedXML", err.Error(), http.StatusBadRequest)
		return
	}

	for _, reqPart := range req.Parts {
		found := false
		for _, uploadPart := range upload.Parts {
			if uploadPart.PartNumber == reqPart.PartNumber {
				reqETag := strings.Trim(reqPart.ETag, "\"")
				if uploadPart.ETag != reqETag {
					writeErrorResponse(w, "InvalidPart", fmt.Sprintf("Part %d ETag mismatch", reqPart.PartNumber), http.StatusBadRequest)
					return
				}
				found = true
				break
			}
		}
		if !found {
			writeErrorResponse(w, "InvalidPart", fmt.Sprintf("Part %d not found", reqPart.PartNumber), http.StatusBadRequest)
			return
		}
	}

	if err := h.storage.CompletePart(bucketName, objectKey, uploadID); err != nil {
		writeErrorResponse(w, "InternalError", err.Error(), http.StatusInternalServerError)
		return
	}

	var totalSize int64
	for _, part := range upload.Parts {
		totalSize += part.Size
	}

	combinedHash := md5.New()
	for _, part := range upload.Parts {
		combinedHash.Write([]byte(part.ETag))
	}
	etag := fmt.Sprintf("%x-%d", combinedHash.Sum(nil), len(upload.Parts))

	obj := &s3types.Object{
		Key:          objectKey,
		Bucket:       bucketName,
		Size:         totalSize,
		ETag:         etag,
		ContentType:  "application/octet-stream",
		LastModified: time.Now(),
		Metadata:     make(map[string]string),
	}

	if err := h.metaStore.PutObject(obj); err != nil {
		writeErrorResponse(w, "InternalError", err.Error(), http.StatusInternalServerError)
		return
	}

	if err := h.metaStore.DeleteMultipartUpload(uploadID); err != nil {
		writeErrorResponse(w, "InternalError", err.Error(), http.StatusInternalServerError)
		return
	}

	result := CompleteMultipartUploadResult{
		Location: fmt.Sprintf("/%s/%s", bucketName, objectKey),
		Bucket:   bucketName,
		Key:      objectKey,
		ETag:     fmt.Sprintf("\"%s\"", etag),
	}

	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(http.StatusOK)
	xml.NewEncoder(w).Encode(result)
}

func (h *MultipartHandler) AbortMultipartUpload(w http.ResponseWriter, r *http.Request, bucketName, objectKey, uploadID string) {
	upload, err := h.metaStore.GetMultipartUpload(uploadID)
	if err != nil {
		writeErrorResponse(w, "NoSuchUpload", "The specified upload does not exist", http.StatusNotFound)
		return
	}

	if upload.Bucket != bucketName || upload.Key != objectKey {
		writeErrorResponse(w, "InvalidRequest", "Bucket or key does not match", http.StatusBadRequest)
		return
	}

	if err := h.storage.AbortMultipart(bucketName, objectKey, uploadID); err != nil {
		writeErrorResponse(w, "InternalError", err.Error(), http.StatusInternalServerError)
		return
	}

	if err := h.metaStore.DeleteMultipartUpload(uploadID); err != nil {
		writeErrorResponse(w, "InternalError", err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
