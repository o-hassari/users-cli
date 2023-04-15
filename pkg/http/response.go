package http

type JSONErrorResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type TokensResponse struct {
	AccessToken  string `json:"access_token,omitempty"`
	RefreshToken string `json:"refresh_token,omitempty"`
}
