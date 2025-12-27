package s3types

import "time"

type Bucket struct {
	Name         string    `json:"name"`
	CreationDate time.Time `json:"creation_date"`
}

type Object struct {
	Key          string            `json:"key"`
	Bucket       string            `json:"bucket"`
	Size         int64             `json:"size"`
	ETag         string            `json:"etag"`
	ContentType  string            `json:"content_type"`
	LastModified time.Time         `json:"last_modified"`
	Metadata     map[string]string `json:"metadata,omitempty"`
}

type MultipartUpload struct {
	UploadID     string    `json:"upload_id"`
	Bucket       string    `json:"bucket"`
	Key          string    `json:"key"`
	Initiated    time.Time `json:"initiated"`
	Parts        []Part    `json:"parts"`
}

type Part struct {
	PartNumber   int       `json:"part_number"`
	ETag         string    `json:"etag"`
	Size         int64     `json:"size"`
	LastModified time.Time `json:"last_modified"`
}

type ListObjectsResult struct {
	Name        string   `xml:"Name"`
	Prefix      string   `xml:"Prefix,omitempty"`
	Marker      string   `xml:"Marker,omitempty"`
	MaxKeys     int      `xml:"MaxKeys"`
	IsTruncated bool     `xml:"IsTruncated"`
	Contents    []Object `xml:"Contents"`
}
