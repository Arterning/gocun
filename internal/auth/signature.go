package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

const (
	algorithm      = "AWS4-HMAC-SHA256"
	serviceName    = "s3"
	signedHeaders  = "host;x-amz-content-sha256;x-amz-date"
	emptyStringSHA = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
)

type SignatureV4 struct {
	credStore *CredentialsStore
}

func NewSignatureV4(credStore *CredentialsStore) *SignatureV4 {
	return &SignatureV4{
		credStore: credStore,
	}
}

func (s *SignatureV4) Authenticate(r *http.Request) error {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return fmt.Errorf("missing Authorization header")
	}

	if !strings.HasPrefix(authHeader, algorithm) {
		return fmt.Errorf("unsupported algorithm")
	}

	credential, signedHeaders, signature, err := parseAuthHeader(authHeader)
	if err != nil {
		return fmt.Errorf("failed to parse Authorization header: %w", err)
	}

	parts := strings.Split(credential, "/")
	if len(parts) != 5 {
		return fmt.Errorf("invalid credential format")
	}

	accessKey := parts[0]
	dateStamp := parts[1]
	region := parts[2]
	service := parts[3]

	secretKey, ok := s.credStore.GetSecretKey(accessKey)
	if !ok {
		return fmt.Errorf("invalid access key")
	}

	amzDate := r.Header.Get("X-Amz-Date")
	if amzDate == "" {
		return fmt.Errorf("missing X-Amz-Date header")
	}

	expectedSignature := s.calculateSignature(r, secretKey, dateStamp, region, service, signedHeaders)

	if signature != expectedSignature {
		return fmt.Errorf("signature does not match")
	}

	return nil
}

func (s *SignatureV4) calculateSignature(r *http.Request, secretKey, dateStamp, region, service string, signedHeadersList string) string {
	canonicalRequest := buildCanonicalRequest(r, signedHeadersList)
	stringToSign := buildStringToSign(canonicalRequest, dateStamp, region, service, r.Header.Get("X-Amz-Date"))
	signingKey := getSignatureKey(secretKey, dateStamp, region, service)
	signature := calculateHMAC(signingKey, []byte(stringToSign))
	return hex.EncodeToString(signature)
}

func buildCanonicalRequest(r *http.Request, signedHeadersList string) string {
	canonicalURI := r.URL.Path
	if canonicalURI == "" {
		canonicalURI = "/"
	}

	canonicalQueryString := buildCanonicalQueryString(r.URL.Query())

	headers := strings.Split(signedHeadersList, ";")
	var canonicalHeaders strings.Builder
	for _, h := range headers {
		h = strings.TrimSpace(h)
		canonicalHeaders.WriteString(h)
		canonicalHeaders.WriteString(":")
		canonicalHeaders.WriteString(strings.TrimSpace(r.Header.Get(h)))
		canonicalHeaders.WriteString("\n")
	}

	payloadHash := r.Header.Get("X-Amz-Content-Sha256")
	if payloadHash == "" {
		payloadHash = emptyStringSHA
	}

	canonicalRequest := fmt.Sprintf("%s\n%s\n%s\n%s\n%s\n%s",
		r.Method,
		canonicalURI,
		canonicalQueryString,
		canonicalHeaders.String(),
		signedHeadersList,
		payloadHash,
	)

	hash := sha256.Sum256([]byte(canonicalRequest))
	return hex.EncodeToString(hash[:])
}

func buildCanonicalQueryString(values url.Values) string {
	if len(values) == 0 {
		return ""
	}

	var keys []string
	for k := range values {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var query strings.Builder
	for i, k := range keys {
		if i > 0 {
			query.WriteString("&")
		}
		query.WriteString(url.QueryEscape(k))
		query.WriteString("=")
		query.WriteString(url.QueryEscape(values.Get(k)))
	}

	return query.String()
}

func buildStringToSign(canonicalRequestHash, dateStamp, region, service, amzDate string) string {
	scope := fmt.Sprintf("%s/%s/%s/aws4_request", dateStamp, region, service)
	return fmt.Sprintf("%s\n%s\n%s\n%s",
		algorithm,
		amzDate,
		scope,
		canonicalRequestHash,
	)
}

func getSignatureKey(secretKey, dateStamp, region, service string) []byte {
	kDate := calculateHMAC([]byte("AWS4"+secretKey), []byte(dateStamp))
	kRegion := calculateHMAC(kDate, []byte(region))
	kService := calculateHMAC(kRegion, []byte(service))
	kSigning := calculateHMAC(kService, []byte("aws4_request"))
	return kSigning
}

func calculateHMAC(key, data []byte) []byte {
	h := hmac.New(sha256.New, key)
	h.Write(data)
	return h.Sum(nil)
}

func parseAuthHeader(authHeader string) (credential, signedHeaders, signature string, err error) {
	authHeader = strings.TrimPrefix(authHeader, algorithm)
	authHeader = strings.TrimSpace(authHeader)

	parts := strings.Split(authHeader, ",")
	if len(parts) != 3 {
		return "", "", "", fmt.Errorf("invalid Authorization header format")
	}

	for _, part := range parts {
		part = strings.TrimSpace(part)
		kv := strings.SplitN(part, "=", 2)
		if len(kv) != 2 {
			continue
		}

		key := strings.TrimSpace(kv[0])
		value := strings.TrimSpace(kv[1])

		switch key {
		case "Credential":
			credential = value
		case "SignedHeaders":
			signedHeaders = value
		case "Signature":
			signature = value
		}
	}

	if credential == "" || signedHeaders == "" || signature == "" {
		return "", "", "", fmt.Errorf("missing required fields in Authorization header")
	}

	return credential, signedHeaders, signature, nil
}

func (s *SignatureV4) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := s.Authenticate(r); err != nil {
			w.Header().Set("Content-Type", "application/xml")
			w.WriteHeader(http.StatusForbidden)
			fmt.Fprintf(w, `<?xml version="1.0" encoding="UTF-8"?>
<Error>
  <Code>SignatureDoesNotMatch</Code>
  <Message>%s</Message>
  <RequestId>%s</RequestId>
</Error>`, err.Error(), r.Header.Get("X-Amz-Request-Id"))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func GetCurrentTime() time.Time {
	return time.Now().UTC()
}

func FormatAmzDate(t time.Time) string {
	return t.Format("20060102T150405Z")
}

func FormatDateStamp(t time.Time) string {
	return t.Format("20060102")
}
