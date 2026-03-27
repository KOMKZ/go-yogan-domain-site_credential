# go-yogan-domain-site_credential

Site credential management domain for authenticated web access.

## For Humans

Manages user-configured site credentials (Cookie, Bearer Token, API Key, Basic Auth)
for accessing login-required websites through LLM AI conversations.

## For AI Agents

- `model.SiteCredential`: Core entity with AES-256-GCM encryption
- `repository.SiteCredentialRepository`: CRUD + domain matching
- `service.SiteCredentialService`: Business logic (create/update/test/decrypt)
- `service.CredentialEncryptionService`: AES-256-GCM encrypt/decrypt
- `model.MatchDomainPattern(pattern, domain)`: Glob matching
