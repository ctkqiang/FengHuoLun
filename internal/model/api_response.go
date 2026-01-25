package model

// APIResponse 通用 API 响应结构体
type APIResponse struct {
	// 状态码
	StatusCode int `json:"status_code" example:"200"`
	// 数据负载
	Data any `json:"data"`
}
