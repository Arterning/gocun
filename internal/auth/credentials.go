package auth

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sync"
)

type Credentials struct {
	AccessKey string
	SecretKey string
}

type CredentialsStore struct {
	mu          sync.RWMutex
	credentials map[string]string
}

func NewCredentialsStore() *CredentialsStore {
	return &CredentialsStore{
		credentials: make(map[string]string),
	}
}

func (cs *CredentialsStore) AddCredentials(accessKey, secretKey string) {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	cs.credentials[accessKey] = secretKey
}

func (cs *CredentialsStore) GetSecretKey(accessKey string) (string, bool) {
	cs.mu.RLock()
	defer cs.mu.RUnlock()
	secretKey, ok := cs.credentials[accessKey]
	return secretKey, ok
}

func (cs *CredentialsStore) GenerateCredentials() (*Credentials, error) {
	accessKey, err := generateRandomKey(20)
	if err != nil {
		return nil, err
	}

	secretKey, err := generateRandomKey(40)
	if err != nil {
		return nil, err
	}

	cs.AddCredentials(accessKey, secretKey)

	return &Credentials{
		AccessKey: accessKey,
		SecretKey: secretKey,
	}, nil
}

func generateRandomKey(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("failed to generate random key: %w", err)
	}
	return hex.EncodeToString(bytes)[:length], nil
}
