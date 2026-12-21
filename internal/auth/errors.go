package auth

import (
	"net/http"

	"fiber-core-rest/internal/errx"
)

// Module is the Nest AuthModule name on error responses.
const Module = "AuthModule"

var (
	UserIsNotAuthorized         = errx.New(Module, 1, http.StatusUnauthorized, "User is not authorized", "ابتدا وارد شوید")
	AccessDenied                = errx.New(Module, 2, http.StatusForbidden, "Access denied", "دسترسی داده نشد")
	InactiveUser                = errx.New(Module, 3, http.StatusBadRequest, "User is inactive", "کاربر غیر فعال است")
	IncorrectUsernameOrPassword = errx.New(Module, 4, http.StatusBadRequest, "The username or password is incorrect", "نام کاربری یا پسورد اشتباه است")
	InValidRefreshToken         = errx.New(Module, 6, http.StatusUnauthorized, "user refreshtoken is incorrect", "refresh توکن اشتباه است")
	IncorrectCurrentPassword    = errx.New(Module, 7, http.StatusBadRequest, "The current password is incorrect", "رمز عبور فعلی اشتباه است")
)
