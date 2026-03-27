package service

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	domainerrors "github.com/KOMKZ/go-yogan-domain-site_credential/errors"
	"github.com/KOMKZ/go-yogan-domain-site_credential/model"
	"github.com/KOMKZ/go-yogan-domain-site_credential/repository"
	"gorm.io/gorm"
)

type SiteCredentialService struct {
	repo       repository.SiteCredentialRepository
	encryption *CredentialEncryptionService
}

func NewSiteCredentialService(repo repository.SiteCredentialRepository, encryption *CredentialEncryptionService) *SiteCredentialService {
	return &SiteCredentialService{repo: repo, encryption: encryption}
}

type CreateCredentialInput struct {
	UserID         uint
	SiteName       string
	DomainPattern  string
	CredentialType model.CredentialType
	Value          string
	HeaderName     string
	ExpiresAt      *time.Time
}

func (s *SiteCredentialService) Create(ctx context.Context, input CreateCredentialInput) (*model.SiteCredential, error) {
	if !input.CredentialType.IsValid() {
		return nil, domainerrors.ErrInvalidCredentialType
	}
	if input.DomainPattern == "" {
		return nil, domainerrors.ErrDomainPatternRequired
	}
	if input.Value == "" {
		return nil, domainerrors.ErrCredentialValueRequired
	}

	existing, _ := s.repo.FindByUserAndPattern(ctx, input.UserID, input.DomainPattern)
	if existing != nil {
		return nil, domainerrors.ErrCredentialAlreadyExists
	}

	cred := &model.SiteCredential{
		UserID:         input.UserID,
		SiteName:       input.SiteName,
		DomainPattern:  input.DomainPattern,
		CredentialType: input.CredentialType,
		HeaderName:     input.HeaderName,
		ExpiresAt:      input.ExpiresAt,
		TestStatus:     model.TestStatusPending,
	}

	if err := s.encryption.Encrypt(cred, input.Value); err != nil {
		return nil, fmt.Errorf("encrypt credential: %w", err)
	}

	if err := s.repo.Create(ctx, cred); err != nil {
		return nil, fmt.Errorf("create credential: %w", err)
	}
	return cred, nil
}

func (s *SiteCredentialService) Update(ctx context.Context, id uint, userID uint, newValue string) (*model.SiteCredential, error) {
	cred, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domainerrors.ErrCredentialNotFound
		}
		return nil, err
	}
	if cred.UserID != userID {
		return nil, domainerrors.ErrCredentialNotOwned
	}
	if newValue != "" {
		if err := s.encryption.Encrypt(cred, newValue); err != nil {
			return nil, fmt.Errorf("encrypt credential: %w", err)
		}
	}
	cred.TestStatus = model.TestStatusPending
	if err := s.repo.Update(ctx, cred); err != nil {
		return nil, err
	}
	return cred, nil
}

func (s *SiteCredentialService) Delete(ctx context.Context, id uint, userID uint) error {
	cred, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domainerrors.ErrCredentialNotFound
		}
		return err
	}
	if cred.UserID != userID {
		return domainerrors.ErrCredentialNotOwned
	}
	return s.repo.Delete(ctx, id)
}

func (s *SiteCredentialService) ListByUser(ctx context.Context, userID uint, page, pageSize int) ([]model.SiteCredential, int64, error) {
	return s.repo.ListByUser(ctx, userID, page, pageSize)
}

func (s *SiteCredentialService) GetDecryptedForDomain(ctx context.Context, userID uint, domain string) (string, *model.SiteCredential, error) {
	cred, err := s.repo.FindByDomain(ctx, userID, domain)
	if err != nil {
		return "", nil, err
	}
	plaintext, err := s.encryption.Decrypt(cred)
	if err != nil {
		return "", nil, fmt.Errorf("decrypt credential: %w", err)
	}
	return plaintext, cred, nil
}

type TestResult struct {
	Success    bool   `json:"success"`
	StatusCode int    `json:"status_code"`
	LatencyMs  int64  `json:"latency_ms"`
	Error      string `json:"error,omitempty"`
}

func (s *SiteCredentialService) TestCredential(ctx context.Context, id uint, userID uint) (*TestResult, error) {
	cred, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domainerrors.ErrCredentialNotFound
		}
		return nil, err
	}
	if cred.UserID != userID {
		return nil, domainerrors.ErrCredentialNotOwned
	}

	plaintext, err := s.encryption.Decrypt(cred)
	if err != nil {
		return nil, fmt.Errorf("decrypt credential: %w", err)
	}

	testURL := fmt.Sprintf("https://%s", cred.DomainPattern)
	if cred.DomainPattern[0] == '*' {
		testURL = fmt.Sprintf("https://%s", cred.DomainPattern[2:])
	}

	start := time.Now()
	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, testURL, nil)
	if err != nil {
		return &TestResult{Success: false, Error: err.Error()}, nil
	}

	switch cred.CredentialType {
	case model.CredentialTypeCookie:
		req.Header.Set("Cookie", plaintext)
	case model.CredentialTypeBearer:
		req.Header.Set("Authorization", "Bearer "+plaintext)
	case model.CredentialTypeAPIKey:
		header := cred.HeaderName
		if header == "" {
			header = "X-API-Key"
		}
		req.Header.Set(header, plaintext)
	case model.CredentialTypeBasic:
		req.Header.Set("Authorization", "Basic "+plaintext)
	}

	resp, err := client.Do(req)
	latency := time.Since(start).Milliseconds()

	now := time.Now()
	cred.LastTestedAt = &now

	if err != nil {
		cred.TestStatus = model.TestStatusFailed
		s.repo.Update(ctx, cred)
		return &TestResult{Success: false, LatencyMs: latency, Error: err.Error()}, nil
	}
	defer resp.Body.Close()

	result := &TestResult{
		StatusCode: resp.StatusCode,
		LatencyMs:  latency,
	}

	if resp.StatusCode >= 200 && resp.StatusCode < 400 {
		result.Success = true
		cred.TestStatus = model.TestStatusSuccess
	} else {
		result.Success = false
		result.Error = fmt.Sprintf("HTTP %d", resp.StatusCode)
		cred.TestStatus = model.TestStatusFailed
	}

	s.repo.Update(ctx, cred)
	return result, nil
}
