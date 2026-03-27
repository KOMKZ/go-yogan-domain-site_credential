package repository

import (
	"context"
	"strings"

	"github.com/KOMKZ/go-yogan-domain-site_credential/model"
	"gorm.io/gorm"
)

type siteCredentialRepoMySQL struct {
	db *gorm.DB
}

func NewSiteCredentialRepository(db *gorm.DB) SiteCredentialRepository {
	return &siteCredentialRepoMySQL{db: db}
}

func (r *siteCredentialRepoMySQL) Create(ctx context.Context, cred *model.SiteCredential) error {
	return r.db.WithContext(ctx).Create(cred).Error
}

func (r *siteCredentialRepoMySQL) FindByID(ctx context.Context, id uint) (*model.SiteCredential, error) {
	var cred model.SiteCredential
	err := r.db.WithContext(ctx).First(&cred, id).Error
	if err != nil {
		return nil, err
	}
	return &cred, nil
}

func (r *siteCredentialRepoMySQL) Update(ctx context.Context, cred *model.SiteCredential) error {
	return r.db.WithContext(ctx).Save(cred).Error
}

func (r *siteCredentialRepoMySQL) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&model.SiteCredential{}, id).Error
}

func (r *siteCredentialRepoMySQL) ListByUser(ctx context.Context, userID uint, page, pageSize int) ([]model.SiteCredential, int64, error) {
	var creds []model.SiteCredential
	var total int64

	query := r.db.WithContext(ctx).Where("user_id = ?", userID)
	query.Model(&model.SiteCredential{}).Count(&total)

	offset := (page - 1) * pageSize
	err := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&creds).Error
	return creds, total, err
}

func (r *siteCredentialRepoMySQL) FindByDomain(ctx context.Context, userID uint, domain string) (*model.SiteCredential, error) {
	var creds []model.SiteCredential
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&creds).Error
	if err != nil {
		return nil, err
	}
	domain = strings.ToLower(domain)
	for _, c := range creds {
		if model.MatchDomainPattern(c.DomainPattern, domain) {
			return &c, nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}

func (r *siteCredentialRepoMySQL) FindByUserAndPattern(ctx context.Context, userID uint, domainPattern string) (*model.SiteCredential, error) {
	var cred model.SiteCredential
	err := r.db.WithContext(ctx).Where("user_id = ? AND domain_pattern = ?", userID, domainPattern).First(&cred).Error
	if err != nil {
		return nil, err
	}
	return &cred, nil
}
