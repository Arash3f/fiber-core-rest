package user

import (
	"net/http"

	"fiber-core-rest/internal/errx"
)

// Module is the Nest UserModule name on error responses.
const Module = "UserModule"

var (
	UsernameIsDuplicated = errx.New(Module, 1, http.StatusBadRequest, "Username is duplicate", "نام کاربری تکراری است")
	UserNotFound         = errx.New(Module, 2, http.StatusBadRequest, "User not found", "کاربر پیدا نشد")
	InvalidSortField     = errx.New(Module, 3, http.StatusBadRequest, "Invalid sort field", "فیلد مرتب‌سازی نامعتبر است")
)
