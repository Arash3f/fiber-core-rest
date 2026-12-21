package httpx

// APIError is the domain error JSON shape for OpenAPI.
type APIError struct {
	Path               string `json:"path"`
	StatusCode         int    `json:"statusCode"`
	Module             string `json:"module"`
	Code               int    `json:"code"`
	Message            string `json:"message"`
	PersianTranslation string `json:"persianTranslation"`
	Timestamp          string `json:"timestamp"`
}
