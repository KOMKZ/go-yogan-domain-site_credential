package service

import (
	"github.com/KOMKZ/go-yogan-domain-site_credential/model"
)

type CredentialEncryptionService struct{}

func NewCredentialEncryptionService() *CredentialEncryptionService {
	return &CredentialEncryptionService{}
}

func (s *CredentialEncryptionService) Encrypt(cred *model.SiteCredential, plaintext string) error {
	return cred.EncryptValue(plaintext)
}

func (s *CredentialEncryptionService) Decrypt(cred *model.SiteCredential) (string, error) {
	return cred.DecryptValue()
}
