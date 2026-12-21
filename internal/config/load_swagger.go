package config

import "strings"

func loadSwagger(e *env, cfg *Config) {
	cfg.SwaggerDocs = strings.Trim(e.need("SWAGGER_DOCS_PATH"), "/")
	cfg.SwaggerPath = strings.Trim(e.need("SWAGGER_PATH"), "/")
	cfg.SwaggerTitle = e.need("SWAGGER_TITLE")
	cfg.SwaggerDescription = e.need("SWAGGER_DESCRIPTION")
}
