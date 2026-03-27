package errors

import (
	"net/http"

	"github.com/KOMKZ/go-yogan-framework/errcode"
)

const ModuleCredential = 54

var (
	ErrNotAuthenticated = errcode.Register(errcode.New(
		ModuleCredential, 3001, "credential",
		"error.credential.not_authenticated", "未认证",
		http.StatusUnauthorized,
	))
	ErrDomainNotAllowed = errcode.Register(errcode.New(
		ModuleCredential, 3002, "credential",
		"error.credential.domain_blocked", "该域名不允许配置凭据",
		http.StatusBadRequest,
	))
	ErrCredentialNotFound = errcode.Register(errcode.New(
		ModuleCredential, 3003, "credential",
		"error.credential.not_found", "站点凭据不存在",
		http.StatusNotFound,
	))
	ErrCredentialAlreadyExists = errcode.Register(errcode.New(
		ModuleCredential, 3004, "credential",
		"error.credential.already_exists", "该域名模式已存在凭据",
		http.StatusConflict,
	))
	ErrCredentialNotOwned = errcode.Register(errcode.New(
		ModuleCredential, 3005, "credential",
		"error.credential.not_owned", "凭据不属于当前用户",
		http.StatusForbidden,
	))
	ErrCredentialExpired = errcode.Register(errcode.New(
		ModuleCredential, 3006, "credential",
		"error.credential.expired", "站点凭据已过期",
		http.StatusGone,
	))
	ErrCredentialDecryptFailed = errcode.Register(errcode.New(
		ModuleCredential, 3007, "credential",
		"error.credential.decrypt_failed", "凭据解密失败",
		http.StatusInternalServerError,
	))
	ErrInvalidCredentialType = errcode.Register(errcode.New(
		ModuleCredential, 3008, "credential",
		"error.credential.invalid_type", "无效的凭据类型",
		http.StatusBadRequest,
	))
	ErrDomainPatternRequired = errcode.Register(errcode.New(
		ModuleCredential, 3009, "credential",
		"error.credential.domain_required", "域名模式不能为空",
		http.StatusBadRequest,
	))
	ErrCredentialValueRequired = errcode.Register(errcode.New(
		ModuleCredential, 3010, "credential",
		"error.credential.value_required", "凭据值不能为空",
		http.StatusBadRequest,
	))
)
