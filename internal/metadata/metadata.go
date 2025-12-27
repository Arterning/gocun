package metadata

import (
	"encoding/json"
	"fmt"
	"time"

	"gocun/pkg/s3types"

	"go.etcd.io/bbolt"
)

var (
	bucketsBucket   = []byte("buckets")
	objectsBucket   = []byte("objects")
	multipartBucket = []byte("multipart")
)

type Store struct {
	db *bbolt.DB
}

func NewStore(dbPath string) (*Store, error) {
	db, err := bbolt.Open(dbPath, 0600, &bbolt.Options{Timeout: 1 * time.Second})
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	err = db.Update(func(tx *bbolt.Tx) error {
		if _, err := tx.CreateBucketIfNotExists(bucketsBucket); err != nil {
			return err
		}
		if _, err := tx.CreateBucketIfNotExists(objectsBucket); err != nil {
			return err
		}
		if _, err := tx.CreateBucketIfNotExists(multipartBucket); err != nil {
			return err
		}
		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to create buckets: %w", err)
	}

	return &Store{db: db}, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) CreateBucket(name string) error {
	return s.db.Update(func(tx *bbolt.Tx) error {
		b := tx.Bucket(bucketsBucket)
		if b.Get([]byte(name)) != nil {
			return fmt.Errorf("bucket already exists: %s", name)
		}

		bucket := &s3types.Bucket{
			Name:         name,
			CreationDate: time.Now(),
		}

		data, err := json.Marshal(bucket)
		if err != nil {
			return err
		}

		return b.Put([]byte(name), data)
	})
}

func (s *Store) DeleteBucket(name string) error {
	return s.db.Update(func(tx *bbolt.Tx) error {
		b := tx.Bucket(bucketsBucket)
		if b.Get([]byte(name)) == nil {
			return fmt.Errorf("bucket does not exist: %s", name)
		}

		objBucket := tx.Bucket(objectsBucket)
		prefix := []byte(name + "/")
		c := objBucket.Cursor()
		for k, _ := c.Seek(prefix); k != nil && len(k) >= len(prefix) && string(k[:len(prefix)]) == string(prefix); k, _ = c.Next() {
			return fmt.Errorf("bucket not empty: %s", name)
		}

		return b.Delete([]byte(name))
	})
}

func (s *Store) GetBucket(name string) (*s3types.Bucket, error) {
	var bucket s3types.Bucket
	err := s.db.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket(bucketsBucket)
		data := b.Get([]byte(name))
		if data == nil {
			return fmt.Errorf("bucket does not exist: %s", name)
		}
		return json.Unmarshal(data, &bucket)
	})
	return &bucket, err
}

func (s *Store) ListBuckets() ([]*s3types.Bucket, error) {
	var buckets []*s3types.Bucket
	err := s.db.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket(bucketsBucket)
		return b.ForEach(func(k, v []byte) error {
			var bucket s3types.Bucket
			if err := json.Unmarshal(v, &bucket); err != nil {
				return err
			}
			buckets = append(buckets, &bucket)
			return nil
		})
	})
	return buckets, err
}

func (s *Store) PutObject(obj *s3types.Object) error {
	return s.db.Update(func(tx *bbolt.Tx) error {
		b := tx.Bucket(objectsBucket)
		key := []byte(obj.Bucket + "/" + obj.Key)
		data, err := json.Marshal(obj)
		if err != nil {
			return err
		}
		return b.Put(key, data)
	})
}

func (s *Store) GetObject(bucket, key string) (*s3types.Object, error) {
	var obj s3types.Object
	err := s.db.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket(objectsBucket)
		data := b.Get([]byte(bucket + "/" + key))
		if data == nil {
			return fmt.Errorf("object does not exist: %s/%s", bucket, key)
		}
		return json.Unmarshal(data, &obj)
	})
	return &obj, err
}

func (s *Store) DeleteObject(bucket, key string) error {
	return s.db.Update(func(tx *bbolt.Tx) error {
		b := tx.Bucket(objectsBucket)
		objKey := []byte(bucket + "/" + key)
		if b.Get(objKey) == nil {
			return fmt.Errorf("object does not exist: %s/%s", bucket, key)
		}
		return b.Delete(objKey)
	})
}

func (s *Store) ListObjects(bucket, prefix string, maxKeys int) ([]*s3types.Object, error) {
	var objects []*s3types.Object
	err := s.db.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket(objectsBucket)
		searchPrefix := []byte(bucket + "/" + prefix)
		c := b.Cursor()

		count := 0
		for k, v := c.Seek(searchPrefix); k != nil && count < maxKeys; k, v = c.Next() {
			keyStr := string(k)
			if len(keyStr) < len(bucket)+1 || keyStr[:len(bucket)+1] != bucket+"/" {
				break
			}

			if prefix != "" && len(keyStr) >= len(searchPrefix) {
				if keyStr[:len(searchPrefix)] != string(searchPrefix) {
					break
				}
			}

			var obj s3types.Object
			if err := json.Unmarshal(v, &obj); err != nil {
				continue
			}
			objects = append(objects, &obj)
			count++
		}
		return nil
	})
	return objects, err
}

func (s *Store) CreateMultipartUpload(upload *s3types.MultipartUpload) error {
	return s.db.Update(func(tx *bbolt.Tx) error {
		b := tx.Bucket(multipartBucket)
		data, err := json.Marshal(upload)
		if err != nil {
			return err
		}
		return b.Put([]byte(upload.UploadID), data)
	})
}

func (s *Store) GetMultipartUpload(uploadID string) (*s3types.MultipartUpload, error) {
	var upload s3types.MultipartUpload
	err := s.db.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket(multipartBucket)
		data := b.Get([]byte(uploadID))
		if data == nil {
			return fmt.Errorf("multipart upload does not exist: %s", uploadID)
		}
		return json.Unmarshal(data, &upload)
	})
	return &upload, err
}

func (s *Store) UpdateMultipartUpload(upload *s3types.MultipartUpload) error {
	return s.db.Update(func(tx *bbolt.Tx) error {
		b := tx.Bucket(multipartBucket)
		data, err := json.Marshal(upload)
		if err != nil {
			return err
		}
		return b.Put([]byte(upload.UploadID), data)
	})
}

func (s *Store) DeleteMultipartUpload(uploadID string) error {
	return s.db.Update(func(tx *bbolt.Tx) error {
		b := tx.Bucket(multipartBucket)
		return b.Delete([]byte(uploadID))
	})
}
