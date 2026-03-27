package do

import (
	"github.com/KOMKZ/go-yogan-domain-site_credential/repository"
	"github.com/KOMKZ/go-yogan-domain-site_credential/service"
	"github.com/samber/do/v2"
	"gorm.io/gorm"
)

func ProvideSiteCredentialService(injector do.Injector) (*service.SiteCredentialService, error) {
	db := do.MustInvoke[*gorm.DB](injector)
	repo := repository.NewSiteCredentialRepository(db)
	encryption := service.NewCredentialEncryptionService()
	return service.NewSiteCredentialService(repo, encryption), nil
}
