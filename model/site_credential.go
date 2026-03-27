package model

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"io"
	"os"
	"strings"
	"time"
)

type CredentialType string

const (
	CredentialTypeCookie CredentialType = "cookie"
	CredentialTypeBearer CredentialType = "bearer"
	CredentialTypeAPIKey CredentialType = "api_key"
	CredentialTypeBasic  CredentialType = "basic"
)

func (ct CredentialType) IsValid() bool {
	switch ct {
	case CredentialTypeCookie, CredentialTypeBearer, CredentialTypeAPIKey, CredentialTypeBasic:
		return true
	}
	return false
}

func ValidCredentialTypes() []CredentialType {
	return []CredentialType{CredentialTypeCookie, CredentialTypeBearer, CredentialTypeAPIKey, CredentialTypeBasic}
}

type TestStatus string

const (
	TestStatusPending TestStatus = "pending"
	TestStatusSuccess TestStatus = "success"
	TestStatusFailed  TestStatus = "failed"
)

type SiteCredential struct {
	ID             uint           `gorm:"primaryKey" json:"id"`
	UserID         uint           `gorm:"not null;index" json:"user_id"`
	SiteName       string         `gorm:"size:100;not null" json:"site_name"`
	DomainPattern  string         `gorm:"size:255;not null" json:"domain_pattern"`
	CredentialType CredentialType `gorm:"size:20;not null" json:"credential_type"`
	EncryptedValue string         `gorm:"type:text;not null" json:"-"`
	HeaderName     string         `gorm:"size:100" json:"header_name,omitempty"`
	ExpiresAt      *time.Time     `json:"expires_at,omitempty"`
	LastTestedAt   *time.Time     `json:"last_tested_at,omitempty"`
	TestStatus     TestStatus     `gorm:"size:20;default:pending" json:"test_status"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
}

func (SiteCredential) TableName() string { return "site_credentials" }

func (sc *SiteCredential) IsExpired() bool {
	if sc.ExpiresAt == nil {
		return false
	}
	return sc.ExpiresAt.Before(time.Now())
}

func (sc *SiteCredential) MaskValue() string {
	return "***"
}

const (
	encryptionPrefix     = "enc:v1:"
	defaultEncryptionKey = "rong-site-credential-dev-secret"
)

func getEncryptionKey() []byte {
	key := os.Getenv("SITE_CREDENTIAL_ENCRYPTION_KEY")
	if key == "" {
		key = defaultEncryptionKey
	}
	hash := sha256.Sum256([]byte(key))
	return hash[:]
}

func (sc *SiteCredential) EncryptValue(plaintext string) error {
	key := getEncryptionKey()
	block, err := aes.NewCipher(key)
	if err != nil {
		return err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return err
	}
	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	sc.EncryptedValue = encryptionPrefix + base64.StdEncoding.EncodeToString(ciphertext)
	return nil
}

func (sc *SiteCredential) DecryptValue() (string, error) {
	if !strings.HasPrefix(sc.EncryptedValue, encryptionPrefix) {
		return sc.EncryptedValue, nil
	}
	encoded := strings.TrimPrefix(sc.EncryptedValue, encryptionPrefix)
	ciphertext, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", err
	}
	key := getEncryptionKey()
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return "", err
	}
	nonce, ct := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ct, nil)
	if err != nil {
		return "", err
	}
	return string(plaintext), nil
}

func MatchDomainPattern(pattern, domain string) bool {
	pattern = strings.ToLower(strings.TrimSpace(pattern))
	domain = strings.ToLower(strings.TrimSpace(domain))
	if pattern == "*" {
		return true
	}
	if pattern == domain {
		return true
	}
	if strings.HasPrefix(pattern, "*.") {
		suffix := pattern[1:]
		return strings.HasSuffix(domain, suffix) || domain == pattern[2:]
	}
	return false
}
