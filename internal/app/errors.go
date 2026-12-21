package app

import (
	"net/http"

	"fiber-core-rest/internal/errx"
)

// Module is the Nest AppModule name on domain errors owned by this package.
const Module = "AppModule"

var NulCharacterNotAllowed = errx.New(Module, 1, http.StatusBadRequest,
	"Input must not contain a NUL character", "ورودی نباید کاراکتر NUL داشته باشد")
