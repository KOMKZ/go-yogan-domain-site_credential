package repository

import (
	"context"

	"github.com/KOMKZ/go-yogan-domain-site_credential/model"
)

type CredentialFilters struct {
	UserID         uint
	CredentialType *model.CredentialType
	Domain         string
	SiteName       string
}

type SiteCredentialRepository interface {
	Create(ctx context.Context, cred *model.SiteCredential) error
	FindByID(ctx context.Context, id uint) (*model.SiteCredential, error)
	Update(ctx context.Context, cred *model.SiteCredential) error
	Delete(ctx context.Context, id uint) error
	ListByUser(ctx context.Context, userID uint, page, pageSize int) ([]model.SiteCredential, int64, error)
	FindByDomain(ctx context.Context, userID uint, domain string) (*model.SiteCredential, error)
	FindByUserAndPattern(ctx context.Context, userID uint, domainPattern string) (*model.SiteCredential, error)
}
