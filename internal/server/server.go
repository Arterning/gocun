package server

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"gocun/internal/api"
	"gocun/internal/auth"
	"gocun/internal/config"
	"gocun/internal/metadata"
	"gocun/internal/storage"
)

type Server struct {
	config         *config.Config
	metaStore      *metadata.Store
	storage        storage.Backend
	bucketHandler  *api.BucketHandler
	objectHandler  *api.ObjectHandler
	multipartHandler *api.MultipartHandler
	authMiddleware *auth.SignatureV4
}

func NewServer(cfg *config.Config, metaStore *metadata.Store, storageBackend storage.Backend, credStore *auth.CredentialsStore) *Server {
	return &Server{
		config:           cfg,
		metaStore:        metaStore,
		storage:          storageBackend,
		bucketHandler:    api.NewBucketHandler(metaStore),
		objectHandler:    api.NewObjectHandler(metaStore, storageBackend),
		multipartHandler: api.NewMultipartHandler(metaStore, storageBackend),
		authMiddleware:   auth.NewSignatureV4(credStore),
	}
}

func (s *Server) Start() error {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.routeRequest)

	handler := s.authMiddleware.Middleware(mux)

	addr := fmt.Sprintf("%s:%d", s.config.Server.Address, s.config.Server.Port)
	log.Printf("Starting server on %s", addr)

	return http.ListenAndServe(addr, handler)
}

func (s *Server) routeRequest(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/")

	if path == "" {
		s.bucketHandler.ListBuckets(w, r)
		return
	}

	parts := strings.SplitN(path, "/", 2)
	bucketName := parts[0]

	if len(parts) == 1 {
		s.handleBucketRequest(w, r, bucketName)
		return
	}

	objectKey := parts[1]
	s.handleObjectRequest(w, r, bucketName, objectKey)
}

func (s *Server) handleBucketRequest(w http.ResponseWriter, r *http.Request, bucketName string) {
	switch r.Method {
	case http.MethodGet:
		s.bucketHandler.ListObjects(w, r, bucketName)
	case http.MethodPut:
		s.bucketHandler.CreateBucket(w, r, bucketName)
	case http.MethodDelete:
		s.bucketHandler.DeleteBucket(w, r, bucketName)
	case http.MethodHead:
		s.bucketHandler.HeadBucket(w, r, bucketName)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleObjectRequest(w http.ResponseWriter, r *http.Request, bucketName, objectKey string) {
	query := r.URL.Query()

	if uploadID := query.Get("uploadId"); uploadID != "" {
		s.handleMultipartRequest(w, r, bucketName, objectKey, uploadID)
		return
	}

	if query.Has("uploads") {
		if r.Method == http.MethodPost {
			s.multipartHandler.InitiateMultipartUpload(w, r, bucketName, objectKey)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
		return
	}

	switch r.Method {
	case http.MethodGet:
		s.objectHandler.GetObject(w, r, bucketName, objectKey)
	case http.MethodPut:
		s.objectHandler.PutObject(w, r, bucketName, objectKey)
	case http.MethodDelete:
		s.objectHandler.DeleteObject(w, r, bucketName, objectKey)
	case http.MethodHead:
		s.objectHandler.HeadObject(w, r, bucketName, objectKey)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleMultipartRequest(w http.ResponseWriter, r *http.Request, bucketName, objectKey, uploadID string) {
	query := r.URL.Query()

	if partNumberStr := query.Get("partNumber"); partNumberStr != "" {
		partNumber, err := strconv.Atoi(partNumberStr)
		if err != nil || partNumber < 1 || partNumber > 10000 {
			http.Error(w, "Invalid part number", http.StatusBadRequest)
			return
		}

		if r.Method == http.MethodPut {
			s.multipartHandler.UploadPart(w, r, bucketName, objectKey, uploadID, partNumber)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
		return
	}

	switch r.Method {
	case http.MethodPost:
		s.multipartHandler.CompleteMultipartUpload(w, r, bucketName, objectKey, uploadID)
	case http.MethodDelete:
		s.multipartHandler.AbortMultipartUpload(w, r, bucketName, objectKey, uploadID)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}
