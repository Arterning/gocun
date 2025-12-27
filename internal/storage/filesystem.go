package storage

import (
	"crypto/md5"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type FilesystemBackend struct {
	dataDir string
}

func NewFilesystemBackend(dataDir string) (*FilesystemBackend, error) {
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create data directory: %w", err)
	}

	return &FilesystemBackend{
		dataDir: dataDir,
	}, nil
}

func (fs *FilesystemBackend) objectPath(bucket, key string) string {
	return filepath.Join(fs.dataDir, bucket, key)
}

func (fs *FilesystemBackend) multipartPath(bucket, key, uploadID string) string {
	return filepath.Join(fs.dataDir, ".multipart", bucket, uploadID, key)
}

func (fs *FilesystemBackend) partPath(bucket, key, uploadID string, partNumber int) string {
	multipartDir := fs.multipartPath(bucket, key, uploadID)
	return filepath.Join(multipartDir, fmt.Sprintf("part-%d", partNumber))
}

func (fs *FilesystemBackend) Put(bucket, key string, data io.Reader, size int64) error {
	objectPath := fs.objectPath(bucket, key)
	dir := filepath.Dir(objectPath)

	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	tmpPath := objectPath + ".tmp"
	file, err := os.Create(tmpPath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}

	_, err = io.Copy(file, data)
	if err != nil {
		file.Close()
		os.Remove(tmpPath)
		return fmt.Errorf("failed to write data: %w", err)
	}

	if err := file.Close(); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("failed to close file: %w", err)
	}

	if err := os.Rename(tmpPath, objectPath); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("failed to rename file: %w", err)
	}

	return nil
}

func (fs *FilesystemBackend) Get(bucket, key string) (io.ReadCloser, error) {
	objectPath := fs.objectPath(bucket, key)
	file, err := os.Open(objectPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("object does not exist: %s/%s", bucket, key)
		}
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	return file, nil
}

func (fs *FilesystemBackend) Delete(bucket, key string) error {
	objectPath := fs.objectPath(bucket, key)
	if err := os.Remove(objectPath); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("object does not exist: %s/%s", bucket, key)
		}
		return fmt.Errorf("failed to delete file: %w", err)
	}
	return nil
}

func (fs *FilesystemBackend) Exists(bucket, key string) bool {
	objectPath := fs.objectPath(bucket, key)
	_, err := os.Stat(objectPath)
	return err == nil
}

func (fs *FilesystemBackend) PutPart(bucket, key, uploadID string, partNumber int, data io.Reader, size int64) (string, error) {
	partPath := fs.partPath(bucket, key, uploadID, partNumber)
	dir := filepath.Dir(partPath)

	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("failed to create directory: %w", err)
	}

	file, err := os.Create(partPath)
	if err != nil {
		return "", fmt.Errorf("failed to create part file: %w", err)
	}
	defer file.Close()

	hash := md5.New()
	writer := io.MultiWriter(file, hash)

	if _, err := io.Copy(writer, data); err != nil {
		os.Remove(partPath)
		return "", fmt.Errorf("failed to write part data: %w", err)
	}

	etag := fmt.Sprintf("%x", hash.Sum(nil))
	return etag, nil
}

func (fs *FilesystemBackend) GetPart(bucket, key, uploadID string, partNumber int) (io.ReadCloser, error) {
	partPath := fs.partPath(bucket, key, uploadID, partNumber)
	file, err := os.Open(partPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open part file: %w", err)
	}
	return file, nil
}

func (fs *FilesystemBackend) CompletePart(bucket, key, uploadID string) error {
	multipartDir := fs.multipartPath(bucket, key, uploadID)
	entries, err := os.ReadDir(multipartDir)
	if err != nil {
		return fmt.Errorf("failed to read multipart directory: %w", err)
	}

	objectPath := fs.objectPath(bucket, key)
	dir := filepath.Dir(objectPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	tmpPath := objectPath + ".tmp"
	outFile, err := os.Create(tmpPath)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer outFile.Close()

	partNumbers := make([]int, 0, len(entries))
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "part-") {
			var partNum int
			if _, err := fmt.Sscanf(entry.Name(), "part-%d", &partNum); err == nil {
				partNumbers = append(partNumbers, partNum)
			}
		}
	}

	for i := 1; i <= len(partNumbers); i++ {
		partPath := fs.partPath(bucket, key, uploadID, i)
		partFile, err := os.Open(partPath)
		if err != nil {
			os.Remove(tmpPath)
			return fmt.Errorf("failed to open part %d: %w", i, err)
		}

		if _, err := io.Copy(outFile, partFile); err != nil {
			partFile.Close()
			os.Remove(tmpPath)
			return fmt.Errorf("failed to copy part %d: %w", i, err)
		}
		partFile.Close()
	}

	if err := os.Rename(tmpPath, objectPath); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("failed to rename file: %w", err)
	}

	os.RemoveAll(multipartDir)

	return nil
}

func (fs *FilesystemBackend) AbortMultipart(bucket, key, uploadID string) error {
	multipartDir := fs.multipartPath(bucket, key, uploadID)
	return os.RemoveAll(multipartDir)
}
