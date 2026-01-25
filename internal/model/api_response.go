package model

type APIResponse struct {
	StatusCode int `json:"status_code"`
	Data       any `json:"data"`
}
